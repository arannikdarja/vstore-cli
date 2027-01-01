# vstore-cli

Small file-backed vector store for toy embeddings and log-archive experiments. It keeps float64 vectors in a JSON file and ranks them with cosine similarity. No database, no cgo, no network.

## What it does
- Stores vectors under string ids; put replaces an existing id.
- Saves atomically by writing `vstore.json.tmp` and renaming it.
- Rejects empty ids, empty vectors, non-finite numbers, and zero-norm vectors.
- Query fails when a stored vector has a different dimension from the query.
- Ties sort by id so output is stable.

## Usage
```sh
printf '[0.1, 0.7, 0.2]' > vec.json
go run ./cmd/vstore put log-2024-01 vec.json
go run ./cmd/vstore query --k 3 vec.json
go run ./cmd/vstore list
go run ./cmd/vstore delete log-2024-01
```
Default store path is `vstore.json`. Each command accepts `--store PATH`.

Query output is tab-separated:
```
log-2024-01  0.998147
log-2024-02  0.871212
```
CLI scores are rounded to six decimal places; ties sort by id.

## Caveats
- Loads the whole JSON file for every command; fine for a few thousand small vectors.
- Linear scan only. No ANN index, metadata filters, or concurrent writers.
- Scores are cosine similarity in [-1, 1]; vectors must be non-zero.

## Tests
```sh
go test ./...
```
