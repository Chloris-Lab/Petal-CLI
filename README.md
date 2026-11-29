# Petal CLI

Go CLI to download, manage and chat with Petal locally. No account, no API key, no
remote backend for inference.

- `petal chat` — interactive conversation (Bubble Tea). Works offline once the model is
  installed.
- `petal run "prompt"` — single prompt, stdout = answer, stderr = diagnostics
  (scriptable).
- `petal models list | info | pull` — local registry, sha256 verification, atomic
  install.

Real inference is done by `python/petal_engine.py` (PyTorch + `petal`, legacy `mini_llm` alias), spawned as a
child process over JSON lines on stdio. The Go binary never reimplements the network
and never converts weights blindly.

**Full documentation: [Petal CLI documentation](https://github.com/Chloris-Lab/Documentation/tree/main/Petal-CLI)**

## Quickstart

Prerequisites:

- Go >= 1.22 (tested with 1.27.1).
- Python 3.11+ with the `Petal` venv for real inference:
  ```
  cd ../Petal
  uv sync
  ```
- Model files: native `models/<dir>/` (`*.pt` + `tok.json`) or an HF export
  (`config.json` + `model.safetensors` + `tokenizer.json`), both produced by
  [Petal](../Petal).

```
cd Petal-CLI
go build -o petal ./cmd/petal
./petal --help

# mock (no model needed)
./petal run --mock "Hello"

# real local model (the engine and python are auto-detected from ../Petal)
./petal run --model ../Petal/models/digit32k/150M "What is 2+2?" --max-tokens 32
./petal chat --model ../Petal/models/digit32k/150M
```

Configuration uses `PETAL_*` variables (`PETAL_PYTHON`, `PETAL_ENGINE_PATH`,
`PETAL_MODELS_DIR`, `PETAL_DEFAULT_MODEL`, `PETAL_CONFIG`) under
`~/Library/Application Support/petal/` on macOS. The previous `MINI_*` variables and
`mini/` paths are still accepted as a fallback.

Usage, configuration file, paths, inference details and model storage live in the
[documentation](https://github.com/Chloris-Lab/Documentation/tree/main/Petal-CLI).
