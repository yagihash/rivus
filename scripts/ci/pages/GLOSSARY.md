# Pages の用語

`scripts/ci/pages/*.jq` の文言は、開発者が普段そのまま使う技術用語を訳さずに書きます。
文言を足すときは、同じものを同じ名前で呼んでください。

分類の名前は `rows.tsv` と `coverage.json` の名前に対応します。凡例の項目(`title`)には短い説明が付きます(`index.jq` の `descs`)。

| 名前 | 意味 |
| --- | --- |
| match | 値が流れる行で、rivus が検出した |
| match(caveat つき) / `match_caveat` | match のうち caveat が付いたもの |
| silent miss / `silent_miss` | 値が流れる行で、検出されず、uncertainty も付かなかった |
| uncertain miss / `uncertain_miss` | 値が流れる行で、検出されず、uncertainty が付いた |
| false positive / `false_positive` | 値が流れない行で、rivus が検出した |
| uncertain false positive | false positive のうち uncertainty が付いたもの |
| control OK / `control_ok` | 値が流れない行で、検出なし |
| implicit flow: 検出あり / 検出なし | implicit flow の行を rivus が検出した / しなかった |
| control_shared | 流れる組と source・sink の位置が同じ control。位置では見分けられないので数えない |

| 用語 | 使い方 |
| --- | --- |
| flow / 値の流れ | 値が source から sink に流れること。「値の流れ」は文章の中で、表の見出しは flow |
| control | 値が流れないように作った行(rivus-bench の対照) |
| fixture, baseline, ratchet, gate | 訳さない |
| callee / caller | 呼ばれた側 / 呼んだ側 |
| call graph, edge | rivus が出す呼び出しの辺。「calls」の節は call graph と呼ぶ |
| context | combos の文脈(call、closure、iface など) |
| combos / programs / axes / std | 節の名前。rivus-bench の combos/、programs/、axes/、stdlib/ |
| shape | scale のチェックで入力を作る形(chain など) |
| N を倍にしたときの増え方 | scale の 2 回の測定の比(上限つき) |
| 仕事量(stats) | `rivus` の stats の数 |
| flag | rivus analyze に渡す flag。「既定の flag」は `-numeric-taint` なし |
| 数え方変更 | 古い履歴と新しい履歴で silent miss の数え方が違う境目 |
| LineOnly | 列が合わず行だけ合う行 |
