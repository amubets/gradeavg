# gradeavg

`gradeavg` computes weighted grade averages from a CSV file and a JSON weights file. It is a small Go command for checking final marks without a spreadsheet.

## Quick start

```sh
go run . grades.csv --weights weights.json
```

Given `grades.csv`:

```csv
student,assignment,score
ada,quiz,90
ada,exam,80
grace,quiz,70
grace,exam,100
```

and `weights.json`:

```json
{"quiz": 0.4, "exam": 0.6}
```

the command prints:

```text
ada: 84.00
grace: 88.00
```

## How it works

- Reads the CSV header and accepts the columns `student`, `assignment`, and `score`.
- Reads assignment weights from a JSON object of name to number.
- Computes `sum(score * weight) / sum(weight)` for each student.
- Preserves the order in which students first appear in the CSV.
- Rejects negative weights, scores outside `0..100`, unknown assignments, and rows without a positive weight.

## Input rules

The CSV must have a header row. Scores are decimal numbers from 0 to 100. Weights may be zero, but each student needs at least one positive weight. Assignment names must match exactly after surrounding spaces are trimmed.

## Options

```text
gradeavg grades.csv --weights w.json
```

`--weights` is required and may also be written as `--weights=w.json`. There are no other flags.

## Development

Run the table-driven tests with:

```sh
go test ./...
```

Clone the project with:

```sh
git clone https://github.com/amubets/gradeavg
cd gradeavg
```

## Limitations

The tool reports to standard output and does not write files. It does not support categories, dropped scores, or per-student weight overrides. See LICENSE for terms.
