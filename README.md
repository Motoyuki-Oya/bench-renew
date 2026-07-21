# bench-renew

[Motoyuki-Oya/bench](https://github.com/Motoyuki-Oya/bench)（Java / Kotlin）のベンチマークを、現代的な言語で再実装したサンドボックスです。

## ベンチマーク内容

元の `bench` と同じ処理を各言語で実装しています。

1. **データ生成**: `10,000,000` 件のファイル名を `i % 4` のパターンで生成する
   | `i % 4` | 生成される値      |
   | ------- | ----------------- |
   | `0`     | `"{i}abcd.jpg"`   |
   | `1`     | `"{i}aaaa.txt"`   |
   | `2`     | `"{i}dcba.png"`   |
   | `3`     | `"{i}aaa.bbb"`    |
2. **フィルタ**: 大文字小文字を無視して `.jpg` / `.png` で終わるものを抽出する
3. **ソート**: 逆順（降順）に並べ替える
4. **計測**: ウォームアップ 1 回のあと、指定回数（既定 3 回）実行して平均 / 最大 / 最小(ms) を出力する

生成データのうち画像ファイルはちょうど半分（`5,000,000` 件）です。

各言語で `sequential`（逐次）に加え、並列化が自然な Rust / Go では `parallel`（並列）も実装しています。Node.js は単一スレッドで実行されるため TypeScript は `sequential` のみです。

## ディレクトリ構成

```
.
├── rust/        # Rust 実装 (std のみ、外部依存なし)
├── go/          # Go 実装
└── typescript/  # TypeScript (Node.js) 実装
```

## 実行方法

### Rust

必要環境: Rust (cargo) 1.83+

```bash
cd rust
cargo test              # テスト
cargo run --release     # ベンチマーク実行 (最適化ビルド推奨)
# 引数で件数・反復回数を指定可能: cargo run --release -- 1000000 5
```

### Go

必要環境: Go 1.22+

```bash
cd go
go test ./...           # テスト
go run .                # ベンチマーク実行
# 引数で件数・反復回数を指定可能: go run . 1000000 5
```

### TypeScript (Node.js)

必要環境: Node.js 20+

```bash
cd typescript
npm install
npm test                # テスト
npm run typecheck       # 型チェック
npm start               # ベンチマーク実行
# 引数で件数・反復回数を指定可能: npm start -- 1000000 5
```

## 参考計測結果

計測環境: Linux x86_64 / 10,000,000 件 / 3 反復。**あくまで参考値**であり、実行環境・CPU コア数・負荷により大きく変動します。言語間の厳密な比較を意図したものではありません（実装の粒度・並列度・ランタイムが異なります）。

| 言語       | sequential | parallel |
| ---------- | ---------- | -------- |
| Rust       | ~970ms     | ~634ms   |
| Go         | ~1226ms    | ~1077ms  |
| TypeScript | ~886ms     | N/A      |

元の Java / Kotlin 実装との比較レポートは [REPORT.md](./REPORT.md) を参照してください。

## ライセンス

元リポジトリ [Motoyuki-Oya/bench](https://github.com/Motoyuki-Oya/bench) に準じます。
