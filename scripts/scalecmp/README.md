# scalecmp

rivus を、形(`internal/testutil/goscalegen` の shape)ごとに大きさ N、2N、4N の入力で走らせ、出力の `stats` から「入力だけで決まる仕事の量」を集め、大きさを倍にしたときの比を出して、上限を超えたら失敗にするコマンド。CI と Pages への接続は別のタスク(scale-ci)。

```sh
make scale-watch                       # ./rivus を作って全部の形を測る
make scale-watch SCALE_JSON=out.json   # JSON(1 回の測定 = 履歴の 1 行)も書く
make scale-watch SCALE_ONLY=scc,dyn    # 一部の形だけ
go run ./scripts/scalecmp -rivus ./rivus -config scripts/scalecmp/shapes.json -json out.json
```

Markdown の表は標準出力、JSON は `-json` のファイル。終了コード: 0 = ゲートを全部通った、1 = ゲートに失敗(どの形、どの指標、どの段で、比がいくつかを出す)、2 = 測れなかった(形が 0、`-only` が知らない形、goscalegen / rivus の失敗、`stats` に指標がない)。測れなかったときは成功にしない。

## 何を測るか

- 仕事の量(`work`): `stats` の `functions` `passes` `reanalyses` `adds_total` `summary_elems` `summary_steps` `levels` `largest_scc`。`-workers 1` に固定して走らせる。同じ入力で 2 回走らせて、全部の形と大きさで同じ数になることを確かめてある(`duration_ms` と時間、メモリは別)。
- 時間とピークのメモリ(`duration_ms`、外から測った `wall_ms`、`summary.memory_peak_bytes`)は記録するだけで、ゲートには使わない。
- ゲート: 形ごとの `gate` の指標について、N→2N と 2N→4N の比(後 / 前)が `max_ratio` を**超えたら**失敗(ちょうどは通る)。仕事の量の値そのものはゲートにしない。0 / 0 は比がない(通る)。前が 0 で後が 0 でないときは無限大で失敗。

## 設定(`shapes.json`)

`defaults` を各形が上書きする。`name`、`gen_shapes`(goscalegen の `-shapes`)、`param`(大きくするフラグ)、`base`(N)、`steps`(大きさの数、2 から 6)、`fixed`(ほかのフラグ。ballast を小さく固定して、比が薄まらないようにする)、`record`、`gate`、`max_ratio`。

今の形: `scc` `widen` `typeschain` `dyn` `giant` `selfcopy` `middleware`。`chain` は入れていない: 鎖が長いと pass の上限(12)に届いて rivus が終了コード 4(不完全)で返り、仕事の量が入力の関数にならない。`gate` の `reanalyses` と `adds_total` は、今の main で形ごとに倍の比が 2.1 以下(`scc` が一番高く、2.0〜2.1)なので、線形を想定する上限 2.5 にしてある。`summary_steps` は `scc` で 2.4 まで上がる(リングの要約の大きさに依る)ので、記録だけ。

## かかる時間

手元(Apple silicon、`-workers 1`)で全部の形と大きさを 1 回通して 15 秒ほど。CI のランナーで 2 分の目安に十分収まる。超えるようなら `base` を減らす。
