# tokcount-cli

Token estimates for source trees when a real tokenizer is overkill. It scans
bytes, groups word runs, and charges punctuation one token each. Good enough
for rough budgets, not for billing.

## What it does

- walks files and directories in lexical order
- uses `bufio.Scanner`; max line length is 4 MiB
- counts ASCII alnum and `_` as one word token per run
- counts each punctuation byte as one token
- treats whitespace as a separator, never a token
- skips hidden directories (`.git`, `.cache`) during walks

## Usage

go install github.com/liut72/tokcount-cli@latest

tokcount corpus/ --json

Sample output:

```
$ tokcount corpus/ --json
{
  "files": [
    {
      "path": "corpus/notes.txt",
      "tokens": 14,
      "lines": 2,
      "bytes": 71
    }
  ],
  "total_tokens": 14,
  "total_files": 1
}
```

## Caveats

- byte-class heuristic, not BPE or model-specific tokenization
- UTF-8 is counted byte by byte, so non-ASCII text is overestimated
- no ignore files, glob filters, or config files
- scanner stops on lines over 4 MiB

## Tests

go test ./...
