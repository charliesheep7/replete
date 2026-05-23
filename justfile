alias b := build

build:
  go build ./cmd/replete && mv replete ~/.local/bin && source ~/.zshrc
