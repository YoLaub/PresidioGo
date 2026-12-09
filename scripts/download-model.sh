#!/usr/bin/env bash
# Downloads a quantized BERT NER model and the onnxruntime library (Linux x64,
# macOS arm64 or x64).
#
#   ./scripts/download-model.sh               English model, Xenova/bert-base-NER (MIT)
#   ./scripts/download-model.sh multilingual  10 languages including French,
#                                             Davlan/bert-base-multilingual-cased-ner-hrl (AFL-3.0)
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"

case "${1:-english}" in
  english)
    model_dir="$root/models/bert-ner"
    hf="https://huggingface.co/Xenova/bert-base-NER/resolve/main" ;;
  multilingual)
    model_dir="$root/models/bert-ner-multilingual"
    hf="https://huggingface.co/Xenova/bert-base-multilingual-cased-ner-hrl/resolve/main" ;;
  *)
    echo "usage: $0 [english|multilingual]" >&2
    exit 2 ;;
esac
ort_dir="$root/models/onnxruntime"
mkdir -p "$model_dir" "$ort_dir"

[ -f "$model_dir/model_quantized.onnx" ] || curl -fL "$hf/onnx/model_quantized.onnx" -o "$model_dir/model_quantized.onnx"
[ -f "$model_dir/vocab.txt" ] || curl -fL "$hf/vocab.txt" -o "$model_dir/vocab.txt"
[ -f "$model_dir/config.json" ] || curl -fL "$hf/config.json" -o "$model_dir/config.json"
[ -f "$model_dir/tokenizer_config.json" ] || curl -fL "$hf/tokenizer_config.json" -o "$model_dir/tokenizer_config.json"

ort_version="1.26.0"
case "$(uname -s)-$(uname -m)" in
  Linux-x86_64)  ort_pkg="onnxruntime-linux-x64-${ort_version}";  ort_lib="libonnxruntime.so" ;;
  Darwin-arm64)  ort_pkg="onnxruntime-osx-arm64-${ort_version}";  ort_lib="libonnxruntime.dylib" ;;
  Darwin-x86_64) ort_pkg="onnxruntime-osx-x86_64-${ort_version}"; ort_lib="libonnxruntime.dylib" ;;
  *) echo "unsupported platform $(uname -s)-$(uname -m): get onnxruntime ${ort_version} by hand" >&2; exit 1 ;;
esac
if [ ! -f "$ort_dir/$ort_lib" ]; then
  curl -fL "https://github.com/microsoft/onnxruntime/releases/download/v${ort_version}/${ort_pkg}.tgz" | tar xz -C "$ort_dir"
  for f in "$ort_dir/${ort_pkg}/lib/"libonnxruntime*; do
    [ -d "$f" ] || cp -P "$f" "$ort_dir/" # skip the macOS .dSYM debug folder
  done
fi
echo "OK: model in $model_dir, runtime in $ort_dir"
echo "Run: ONNXRUNTIME_LIB=models/onnxruntime/$ort_lib go run -tags onnx ./examples/ner"
