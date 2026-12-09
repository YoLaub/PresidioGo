# Downloads a quantized BERT NER model and the onnxruntime library for Windows.
#   ./scripts/download-model.ps1               English model, Xenova/bert-base-NER (MIT)
#   ./scripts/download-model.ps1 multilingual  10 languages including French,
#                                              Davlan/bert-base-multilingual-cased-ner-hrl (AFL-3.0)
param([ValidateSet("english", "multilingual")][string]$Model = "english")
$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
if ($Model -eq "multilingual") {
    $modelDir = Join-Path $root "models\bert-ner-multilingual"
    $hf = "https://huggingface.co/Xenova/bert-base-multilingual-cased-ner-hrl/resolve/main"
} else {
    $modelDir = Join-Path $root "models\bert-ner"
    $hf = "https://huggingface.co/Xenova/bert-base-NER/resolve/main"
}
$ortDir = Join-Path $root "models\onnxruntime"
New-Item -ItemType Directory -Force $modelDir | Out-Null
New-Item -ItemType Directory -Force $ortDir | Out-Null

$files = @{
    "$hf/onnx/model_quantized.onnx" = Join-Path $modelDir "model_quantized.onnx"
    "$hf/vocab.txt"                 = Join-Path $modelDir "vocab.txt"
    "$hf/config.json"               = Join-Path $modelDir "config.json"
    "$hf/tokenizer_config.json"     = Join-Path $modelDir "tokenizer_config.json"
}
foreach ($url in $files.Keys) {
    $dest = $files[$url]
    if (-not (Test-Path $dest)) {
        Write-Host "Downloading $url"
        Invoke-WebRequest -Uri $url -OutFile $dest
    }
}

$ortVersion = "1.26.0"
$ortZip = Join-Path $ortDir "onnxruntime.zip"
$dll = Join-Path $ortDir "onnxruntime.dll"
if (-not (Test-Path $dll)) {
    $url = "https://github.com/microsoft/onnxruntime/releases/download/v$ortVersion/onnxruntime-win-x64-$ortVersion.zip"
    Write-Host "Downloading $url"
    Invoke-WebRequest -Uri $url -OutFile $ortZip
    Expand-Archive $ortZip -DestinationPath $ortDir -Force
    Copy-Item (Join-Path $ortDir "onnxruntime-win-x64-$ortVersion\lib\*.dll") $ortDir
    Remove-Item $ortZip -Confirm:$false
}
Write-Host "OK: model in $modelDir, runtime in $ortDir"
Write-Host 'Run: $env:ONNXRUNTIME_LIB="models\onnxruntime\onnxruntime.dll"; go run -tags onnx ./examples/ner'
