.PHONY: run test

run:
	@day=$$(seq 1 12 | fzf --prompt='day> ' --height=15 --reverse) && go run . -day $$day

test:
	go test ./...
