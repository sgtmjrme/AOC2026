# Advent of Code 2026 (Python -> Go)

Each day lives in its own subdirectory (`day01/`, `day02/`, ...) so every day can have its own `package main` in Go without `main()` symbol conflicts across days.

## Scaffolding a new day

```bash
./new_day.sh 1
```

This creates `day01/` with:
- `day01.py` — Python starter (`p1`, `p2`, `parse`)
- `main.go` — Go starter (`p1`, `p2`, `parse`, defaults to `sample.txt` or pass `input.txt` as an argument)
- `main_test.go` — Go unit test against `sample.txt`
- `sample.txt` & `input.txt` — puzzle data files

## Running solutions

**Python:**
```bash
python3 day01/day01.py
```

**Go:**
```bash
cd day01
go run .              # runs with sample.txt
go run . input.txt    # runs with input.txt
go test -v            # runs main_test.go
```
