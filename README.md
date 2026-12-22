# advent_of_code

My solutions to [Advent of Code](https://adventofcode.com) puzzles, written in Go.

## Layout

Each year lives in its own directory, with one folder per day (or a single file for older years):

```
2023/        day_01.go
2024/problem/  1.go, 2.go, ... 22.go
2025/        1/1.go, 2/2.go, ... 12/12.go
2026/        1/1.go
```

## Running a solution

Solutions read their puzzle input from a relative path (e.g. `1.txt`), so run them from the directory that contains the input:

```sh
cd 2025/9
go run 9.go
```

## Puzzle inputs

Inputs are not committed. Per Advent of Code's request, `*.txt` files are git-ignored, so add your own `1.txt` alongside the solution before running it.
