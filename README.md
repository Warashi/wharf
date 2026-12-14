# wharf

wharf は ghq・git-wit・chelly を束ねる全画面の TUI です。ghq 配下の repository を取ってきて、chelly handoff の clone で agent に作業させ、その結果を git-wit の worktree に取り込んで PR を作るまでを 1 画面で回します。

## 使い方

```sh
wharf
```

PATH にある `ghq`・`git-wit`・`chelly`・`git`・`gh` を子プロセスとして呼びます。

## ドキュメント

- 外部挙動: [docs/requirements.md](docs/requirements.md)
- 設計意図と内部構造: [docs/architecture.md](docs/architecture.md)

## License

Apache-2.0
