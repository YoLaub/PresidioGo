//go:build onnx

// Package onnx implements nlp.Engine with a BERT NER model in ONNX format,
// through onnxruntime (cgo). Built only with `go build -tags onnx`.
//
// Files expected in the model folder: model_quantized.onnx (or
// model.onnx), vocab.txt, config.json (id2label). See scripts/download-model.*
package onnx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"

	ort "github.com/yalue/onnxruntime_go"

	"github.com/YoLaub/PresidioGo/internal/nlp/bertner"
	"github.com/YoLaub/PresidioGo/nlp"
)

// windowSize is the inference window size (tokens, without [CLS]/[SEP]).
// 256 rather than BERT's maximum (512): high positions are less well
// trained (labels degrade at the end of the sequence), and since attention
// is O(n²), two windows of 256 cost less than one of 512.
const windowSize = 254

// windowOverlap is the overlap (in tokens) between windows on long texts:
// an entity cut at a window edge is whole in the next one as long as it is
// shorter than windowOverlap tokens.
const windowOverlap = 64

// Engine runs a BERT NER ONNX model. Safe for concurrent use: onnxruntime
// sessions are safe for concurrent Run calls, and the RWMutex only guards
// the life cycle (Load/Destroy); inferences run in parallel under the read
// lock.
type Engine struct {
	modelDir string
	libPath  string

	mu      sync.RWMutex
	loaded  bool
	tok     *bertner.Tokenizer
	session *ort.DynamicAdvancedSession
	labels  []string
}

// Option configures the engine.
type Option func(*Engine)

// WithLibrary sets the path of the onnxruntime library (onnxruntime.dll /
// libonnxruntime.so). Default: the ONNXRUNTIME_LIB environment variable,
// else the bare name, resolved by the OS.
func WithLibrary(path string) Option {
	return func(e *Engine) { e.libPath = path }
}

// New creates the engine for a model folder. Load does the actual loading.
func New(modelDir string, opts ...Option) *Engine {
	e := &Engine{modelDir: modelDir, libPath: os.Getenv("ONNXRUNTIME_LIB")}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Load initializes onnxruntime, the vocabulary and the session.
func (e *Engine) Load() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.loaded {
		return nil
	}

	if e.libPath != "" {
		ort.SetSharedLibraryPath(e.libPath)
	}
	if !ort.IsInitialized() {
		if err := ort.InitializeEnvironment(); err != nil {
			return fmt.Errorf("onnx: initializing onnxruntime: %w", err)
		}
	}

	vocab, err := os.Open(filepath.Join(e.modelDir, "vocab.txt"))
	if err != nil {
		return fmt.Errorf("onnx: vocab.txt: %w", err)
	}
	defer vocab.Close()
	// bert-base-NER is a CASED model: case carries the signal of proper
	// nouns. Lowercase only if tokenizer_config.json asks for it.
	if e.tok, err = bertner.NewTokenizer(vocab, doLowerCase(e.modelDir)); err != nil {
		return err
	}

	if e.labels, err = loadLabels(filepath.Join(e.modelDir, "config.json")); err != nil {
		return err
	}

	modelPath := filepath.Join(e.modelDir, "model_quantized.onnx")
	if _, err := os.Stat(modelPath); err != nil {
		modelPath = filepath.Join(e.modelDir, "model.onnx")
	}
	e.session, err = ort.NewDynamicAdvancedSession(modelPath,
		[]string{"input_ids", "attention_mask", "token_type_ids"},
		[]string{"logits"}, nil)
	if err != nil {
		return fmt.Errorf("onnx: session: %w", err)
	}
	e.loaded = true
	return nil
}

// Process tokenizes the text and runs the model on overlapping windows
// (long texts), in parallel since onnxruntime sessions are safe for
// concurrent Run calls, then aggregates the BIO labels into NER entities
// (offsets in runes).
func (e *Engine) Process(_ context.Context, text, _ string) (*nlp.Artifacts, error) {
	if err := e.Load(); err != nil {
		return nil, err
	}
	tokens := e.tok.Tokenize(text)
	if len(tokens) == 0 {
		return &nlp.Artifacts{}, nil
	}

	windows := bertner.Windows(tokens, windowSize, windowSize-windowOverlap)
	perWin := make([][]bertner.Entity, len(windows))
	errs := make([]error, len(windows))
	var wg sync.WaitGroup
	for w, win := range windows {
		wg.Add(1)
		go func(w int, win []bertner.Token) {
			defer wg.Done()
			perWin[w], errs[w] = e.processWindow(win)
		}(w, win)
	}
	wg.Wait()

	var all []bertner.Entity
	for w := range windows {
		if errs[w] != nil {
			return nil, errs[w]
		}
		all = append(all, perWin[w]...)
	}
	entities := bertner.MergeEntities(all)

	artifacts := &nlp.Artifacts{}
	for _, t := range tokens {
		artifacts.Tokens = append(artifacts.Tokens, t.Text)
	}
	for _, ent := range entities {
		artifacts.NerEntities = append(artifacts.NerEntities, nlp.NerEntity{
			Label: ent.Label, Start: ent.Start, End: ent.End, Score: ent.Score,
		})
	}
	return artifacts, nil
}

// processWindow runs the model on one window of tokens.
func (e *Engine) processWindow(tokens []bertner.Token) ([]bertner.Entity, error) {
	seq := len(tokens) + 2
	ids := make([]int64, seq)
	mask := make([]int64, seq)
	types := make([]int64, seq)
	ids[0] = int64(e.tok.ID("[CLS]"))
	for i, t := range tokens {
		ids[i+1] = int64(t.ID)
	}
	ids[seq-1] = int64(e.tok.ID("[SEP]"))
	for i := range mask {
		mask[i] = 1
	}

	logits, shape, err := e.run(ids, mask, types)
	if err != nil {
		return nil, err
	}
	numLabels := int(shape[2])

	labels := make([]bertner.TokenLabel, len(tokens))
	for i := range tokens {
		// +1: shift of the [CLS] token at the start of the sequence.
		row := logits[(i+1)*numLabels : (i+2)*numLabels]
		idx, score := softmaxArgmax(row)
		if idx < len(e.labels) {
			labels[i] = bertner.TokenLabel{Label: e.labels[idx], Score: score}
		}
	}
	return bertner.Aggregate(tokens, labels), nil
}

func (e *Engine) run(ids, mask, types []int64) ([]float32, []int64, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.session == nil {
		return nil, nil, errors.New("onnx: session destroyed")
	}

	seq := int64(len(ids))
	shape := ort.NewShape(1, seq)
	idsT, err := ort.NewTensor(shape, ids)
	if err != nil {
		return nil, nil, err
	}
	defer idsT.Destroy()
	maskT, err := ort.NewTensor(shape, mask)
	if err != nil {
		return nil, nil, err
	}
	defer maskT.Destroy()
	typesT, err := ort.NewTensor(shape, types)
	if err != nil {
		return nil, nil, err
	}
	defer typesT.Destroy()

	outputs := []ort.Value{nil}
	if err := e.session.Run([]ort.Value{idsT, maskT, typesT}, outputs); err != nil {
		return nil, nil, fmt.Errorf("onnx: inference: %w", err)
	}
	out := outputs[0].(*ort.Tensor[float32])
	defer out.Destroy()

	data := make([]float32, len(out.GetData()))
	copy(data, out.GetData())
	return data, out.GetShape(), nil
}

// Destroy releases the session.
func (e *Engine) Destroy() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.session != nil {
		e.session.Destroy()
		e.session = nil
		e.loaded = false
	}
}

func softmaxArgmax(logits []float32) (int, float64) {
	maxIdx, maxVal := 0, float32(math.Inf(-1))
	for i, v := range logits {
		if v > maxVal {
			maxIdx, maxVal = i, v
		}
	}
	var sum float64
	for _, v := range logits {
		sum += math.Exp(float64(v - maxVal))
	}
	return maxIdx, 1.0 / sum
}

// doLowerCase reads do_lower_case from tokenizer_config.json (default
// false: the usual NER models are cased).
func doLowerCase(modelDir string) bool {
	raw, err := os.ReadFile(filepath.Join(modelDir, "tokenizer_config.json"))
	if err != nil {
		return false
	}
	var cfg struct {
		DoLowerCase bool `json:"do_lower_case"`
	}
	if json.Unmarshal(raw, &cfg) != nil {
		return false
	}
	return cfg.DoLowerCase
}

// loadLabels reads id2label from the Hugging Face config.json.
func loadLabels(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("onnx: config.json: %w", err)
	}
	var cfg struct {
		Id2Label map[string]string `json:"id2label"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("onnx: config.json: %w", err)
	}
	type kv struct {
		id    int
		label string
	}
	pairs := make([]kv, 0, len(cfg.Id2Label))
	for k, v := range cfg.Id2Label {
		id, err := strconv.Atoi(k)
		if err != nil {
			return nil, fmt.Errorf("onnx: id2label: %w", err)
		}
		pairs = append(pairs, kv{id, v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].id < pairs[j].id })
	labels := make([]string, len(pairs))
	for i, p := range pairs {
		labels[i] = p.label
	}
	return labels, nil
}
