# ベンチマーク比較レポート

ベースにした [Motoyuki-Oya/bench](https://github.com/Motoyuki-Oya/bench)（Java / Kotlin）と、本リポジトリの現代的な言語実装（Rust / Go / TypeScript）を**同一マシン**で実行し、比較した結果をまとめます。

## 計測環境

| 項目 | 値 |
| --- | --- |
| CPU | Intel Xeon Platinum 8559C（8 論理コア） |
| メモリ | 31 GiB |
| OS | Ubuntu 22.04 (Linux x86_64) |
| Java | Temurin OpenJDK 21.0.4（`--enable-preview`） |
| Kotlin | 2.0.0（Gradle plugin, JVM 21 上で実行） |
| Rust | rustc/cargo 1.83.0（`--release`, LTO 有効） |
| Go | go 1.22.5 |
| Node.js | v20.18.1（TypeScript は tsx で実行） |

処理内容はいずれも共通で、**1,000万件のファイル名を生成 → `.jpg`/`.png` を抽出 → 逆順（降順）ソート**です。画像ファイルはちょうど半分の 5,000,000 件で、全実装が `5000000` を出力することを確認しています。

## 生の計測結果

### 元実装（Java / Kotlin, `bench.Benchmark`）

Java 側はウォームアップ1回 + 3反復の平均。Kotlin は `main` 実行時の 2〜5 回目の平均です。

| 実装（バリアント） | 平均 | 補足 |
| --- | --- | --- |
| Java: 外部Stream版 | **125ms** | `parallelStream().filter(isImageFile).sorted()` — フィルタ**と**ソートを並列実行 |
| Java: 外部Stream版 Set | 128ms | 入力が `TreeSet`（既ソート済）+ 並列 |
| Java: 外部Stream(Pattern)版 | 196ms | 正規表現 `Pattern` で判定 + 並列 |
| Java: 内部Stream版 | 282ms | 並列フィルタ + **逐次**ソート |
| Java: 内部ArrayList版 | 316ms | 逐次ループ（`toLowerCase` なしの `endsWith`）+ 逐次ソート |
| Kotlin | **92ms** | `parallelStream().filter(::isImageFile).sorted()` — Java 外部Stream版と同等 |

### 本リポジトリの実装

ウォームアップ1回 + 3反復の平均。`parallel` はフィルタのみ並列、ソートは逐次。

| 言語 | sequential | parallel |
| --- | --- | --- |
| Rust | 677ms | 497ms |
| Go | 1239ms | 1080ms |
| TypeScript | 847ms | N/A（Node.js は単一スレッド） |

## 重要な注意（そのまま横並び比較はできません）

言語性能の厳密な比較ではありません。計測方法・アルゴリズム粒度が実装ごとに異なります。

1. **ソートの並列度が違う**: 元実装で最速の Java/Kotlin（92〜125ms）は `parallelStream().sorted()` で**ソートまで並列**に行います。一方、本リポジトリの `parallel` は**フィルタのみ並列でソートは逐次**です。5,000,000 件の文字列ソートが支配的なため、この差が大きく効いています。
2. **`toLowerCase` の有無**: Java の「内部ArrayList版(316ms)」は `endsWith` のみで小文字化しません。Rust/Go/TS と Java/Kotlin の他バリアントは小文字化します。Rust/Go/TS は全 1,000万件で小文字化のため一時文字列のアロケーションが発生します。
3. **JIT ウォームアップ**: JVM は同一プロセス内で繰り返し実行するうちに JIT 最適化が効き、非常に速くなります（Java/Kotlin 有利）。ネイティブ（Rust/Go）は起動時から最適化済みですが、プロセスをまたいだ計測です。
4. **計測手法の差**: Java/Kotlin は各自の harness、Rust/Go/TS は共通 harness を使用。GC の有無やメモリモデルも異なります。

## 考察

- **同条件に最も近い比較**（逐次フィルタ + 逐次ソート）: Java 内部Stream版 282ms / 内部ArrayList版 316ms に対し、Rust 677ms・Go 1239ms・TS 847ms。JVM の Timsort（文字列の hashCode キャッシュ + JIT）は非常に強力で、逐次でも速いことが分かります。
- **ソートまで並列化すると桁が変わる**: Java/Kotlin の 92〜125ms が示す通り、この処理の支配項はソートです。Rust/Go でも**並列ソート**（Rust なら rayon の `par_sort`、Go なら並列マージ）を導入すれば同等以上に短縮できる余地があります。現状の Rust `parallel`(497ms) はフィルタのみ並列のため差が残っています。
- **Rust のアロケーション**: 全件 `to_ascii_lowercase()` で一時 String を確保しているのがコスト源。`ends_with` を小文字化なしのバイト比較（大小無視の末尾一致）に置き換えれば大きく改善する見込みです。
- **TypeScript** は単一スレッドながら 847ms と健闘。V8 の文字列処理と `Array.prototype.sort` が効いています。

## 結論

「1000万件フィルタ + 500万件ソート」のこのワークロードでは **ソートの並列化が最重要**です。元の Java/Kotlin が速いのは主に**並列ソート + JIT** によるもので、言語自体の絶対性能差だけを示すものではありません。本リポジトリ実装で同じ土俵に乗せるには、各言語で並列ソートと小文字化アロケーション削減を行うのが次の改善ポイントです。

> 数値はいずれも参考値であり、実行環境・CPU コア数・負荷・ランタイム差により変動します。
