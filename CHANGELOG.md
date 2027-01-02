# Changelog

## [v0.6.1](https://github.com/yagihash/rivus/compare/v0.6.0...v0.6.1) - 2027-01-02

### Bug Fixes
- fix(taint): follow Rust closures in Rust only (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2550
- fix(taint): keep a write that a held element absorbs (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2554
- fix(taint): keep flows through a copy written back to *param (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2555
- fix(taint): drop a field's old value a written-back copy wrote (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2557
### Other changes
- docs(changelog): name the released version v0.6.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2547
- test(bench): raise rivus-bench to v0.81.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2545
- refactor(taint): decide the alias properties of a function in one place by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2546
- perf(taint): place a copy's destination once per source cell by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2549
- perf(taint): keep the answers of the walk of the declared types by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2551
- perf(taint): look once at the elements a copy cannot tell apart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2552
- test(bench): count a Dart late call through x$init as one edge by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2558
- perf(ir): keep the answers of TypeCanon.Canon by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2559
- test(bench): notice a lost call of a Dart initializer at one read by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2560

## [v0.6.0](https://github.com/yagihash/rivus/compare/v0.5.1...v0.6.0) - 2027-01-02

- **Breaking:** `rivus index` now exits 4 and writes nothing when it can read none of the Go packages; before, it exited 0 and wrote an empty graph (https://github.com/yagihash/rivus/pull/2307).

### Features
- feat(modelfile): let a user's model say reads_config of a function by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2262
- feat(stats): count the sink reaches and judge them in the self-analysis by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2263
- feat(modelfile): let a source say its value is checked from the start by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2268
- feat(modelfile): take three more facts in only_when (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2272
- feat(report): list and count the flows already_checked takes away by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2271
- feat(packs): stand for Go's protobuf bodies (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2273
- feat(rules): report text/css injection as css_injection, not xss by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2274
- feat(modelfile): let a field: row make an assignment a sink by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2277
- feat(packs): shipped rows for gRPC's lower packages (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2275
- feat(taint): collect sinks inside Go dependencies, off by default by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2282
- feat(modelfile): sinks on: return of a function assigned to a field by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2291
- feat(taint): note, not report, a received request passed on as it is by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2292
- feat(taint): report a made request that is sent as it is only once by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2296
- feat(models): report ssrf where a request is sent (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2297
- feat(cmd): add -untrusted to read Go code that is not trusted by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2305
- feat(cmd): name the Go modules that were left out of the analysis by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2319
- feat(load): read unread packages with the module's Go (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2318
- feat: show the place a Go //line directive gives as directive_position by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2324
- feat(models): follow io.Copy and WriteTo into responses (adds findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2326
- feat(graphdb): keep directive_position in the graph file by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2328
- feat(model): leave out model entries whose signature is not the function's by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2342
- feat(model): leave out a Dart entry whose signature does not fit by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2345
- feat(taint): note a write through what a Go method made by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2344
- feat(stats): name the largest functions and warn when one grows 50% by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2375
- feat(cli): say which -batch jobs did not share the load, and why by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2387
- feat(model): let a move write what a function throws (to: throw) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2436
- feat(probe): analyse targets in batches so heavy ones are cut alone by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2514
- feat(probe): compare cut functions again trusting the callees' rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2520
- feat(packs): bundle fiber v2 sources and sinks (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2529
- feat(goir): list what named types that are no struct are by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2534
- feat(probe): compare the rows of the bundled packs and count them by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2537
### Bug Fixes
- fix(taint): follow values assigned after a Go defer (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2265
- fix(taint): keep fields of elements handed out of lists (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2264
- fix(taint): find a parameter's value read back by key (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2270
- fix(taint): keep a fixed URL host clean past url.Parse (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2278
- fix(taint): follow a returned argument in Go (findings change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2276
- fix(taint): note a finding whose cell widened the parts of a parameter by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2283
- fix(sites): read argN.F by the type declaration (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2284
- fix(taint): honor a call's own condition for dependency sinks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2287
- fix(taint): keep a dependency's sink the call's rows do not speak of by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2289
- fix(models): move joined URLs field by field (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2285
- fix(taint): no ssrf for a path or query on a URL (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2295
- fix(taint): don't panic on a recovered value an unread function had by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2298
- fix(taint): keep conditional_nodes when a call is applied again by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2300
- fix(taint): treat a copy of a received request as the received one by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2301
- fix(lastguard): remove a working tree by directory descriptors by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2303
- fix(load): trim tool output in load messages by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2302
- fix(cmd): write the standard error through one function by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2304
- fix(cmd): fail an index that read no Go package, name a too old go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2307
- fix(cmd): say a wrong number of arguments by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2306
- fix(cmd): write no graph file from analyze -db when nothing was built by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2312
- fix(models): no false ssrf from the context of WithContext and Clone by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2315
- fix(goir): report the file and line that hold the code by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2320
- fix(models): json/xml decode writes what &x holds (may add findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2325
- fix(taint): note pointer_alias on model and map writes through an alias by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2329
- fix(graph): find a target by the place that a //line directive gives by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2330
- fix(taint): no write into a map or slice held by an any (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2337
- fix(models): more findings through fmt.Sscan, ReadFrom, bufio WriteTo by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2338
- fix(taint): note pointer_alias on writes a called body makes by an alias by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2336
- fix(taint): follow writes through objects Go constructors return by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2327
- fix(taint): note pointer_alias on writes past an aliased pointer (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2343
- fix(sigcheck): check a method of a generic alias with its type arguments by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2349
- fix(cmd): say what a signature check left unsaid or said wrongly by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2350
- fix(cmd): list rules with type arguments that take no effect by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2351
- fix(cmd): use the words of the model files on stderr and in help by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2354
- fix(model): name the file, line and function in model file errors by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2355
- fix(taint): find writes through Go interface parameters (new findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2348
- fix: report xss from w.Write on a writer parameter (more findings, Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2358
- fix(taint): follow writes through a kept interface (Go, more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2359
- fix(taint): follow writes through a returned interface (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2362
- fix(taint): follow an alias row of an interface argument (Go, more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2364
- fix(taint): note a write through a held value that is not told (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2365
- fix(taint): note a row's write that may reach a response (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2367
- fix(taint): add flows through a handed-on constructor result (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2366
- fix(taint): note a model's write to a writer read from a variable (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2368
- fix(taint): note a kept row writer of an object made here (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2369
- fix(taint): note writes through a parameter's interface field (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2371
- fix(taint): follow writes through a parameter as interface (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2378
- fix(taint): note lost writes through made objects and joins (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2377
- fix(taint): more findings: writes via a struct in an interface (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2382
- fix(taint): more findings: writes through what a Go constructor handed on by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2385
- fix(taint): note captured pointers put into a closure's argument (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2384
- fix(taint): keep notes of unknown writes whatever order is searched (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2391
- fix(taint): find flows through pointers that Go struct copies share by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2394
- fix(taint): follow field pointers shared by two parameters (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2395
- fix(taint): keep values of elements picked by == (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2397
- fix(taint): keep fields apart when Go reads an element (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2399
- fix(taint): follow objects shared through parameters (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2398
- fix(taint): keep a write to a container out of what its closures captured by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2400
- fix(taint): Go interface passed on keeps its type (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2402
- fix(taint): see one object through two Go results (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2403
- fix(taint): follow objects appended to a field's slice (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2405
- fix(taint): narrow Dart calls by the made class (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2406
- fix(taint): follow writes through asserted Go pointers (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2407
- fix(taint): keep Dart fields apart in containers (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2396
- fix(taint): keep fields of literal elements in Go getters (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2404
- fix(taint): no sink in a branch constant fields never take (fewer FPs) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2409
- fix(taint): follow writes through wrappers in Dart (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2411
- fix(taint): follow Go map values, named arrays, boxed writers (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2413
- fix(taint): take only the arm a constant name picks (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2415
- fix(taint): follow writes through stored Go interfaces (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2412
- fix(taint): keep fields apart in Dart List.add (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2410
- fix(taint): follow writes via later Go results (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2416
- fix(taint): see one object through two fields of a result (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2414
- fix(taint): follow writes through Go channels (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2417
- fix(taint): follow chained interface returns (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2418
- fix(dart): move the cells of Map.entries, not the map (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2420
- fix(taint): note Dart flows that are not followed by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2421
- fix(taint): note what an own RoundTripper gets from http.Client (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2422
- fix(taint): note a Dart value an SDK exception may carry to a catch by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2425
- fix(taint): fewer Dart false positives on list element reads and copies by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2427
- fix(taint): fewer findings for Dart closures that only read fields by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2428
- fix(taint): Dart map results are elements (more found, fewer false) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2432
- fix(model): carry strings.Replacer's new strings (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2423
- fix(taint): keep value fields apart on Dart map copies (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2435
- fix(taint): follow elements a Go function returns (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2434
- fix(taint): find a Dart list's values in a lone '$x' (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2441
- fix(taint): follow interface elements Go returns (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2438
- fix(taint): follow Dart objects through wider types (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2440
- fix(model): follow values in Dart SDK exceptions (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2437
- fix(taint): keep shared fields through a wrapping function (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2442
- fix(taint): tag kinds of values in one container (fewer findings, Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2424
- fix(dart): follow abstract fields to their implementers (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2445
- fix(dart): interpolate only what toString returns (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2446
- fix(taint): follow pointers in appended struct elements (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2444
- fix(dart): follow getters and setters of dynamic values (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2448
- fix(taint): follow a returned field of a copied element (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2449
- fix(dart): keep what a dynamic value's method returns (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2450
- fix(taint): follow returns of several implementations (adds findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2451
- fix(taint): keep kind tags across functions (fewer findings, Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2453
- fix(taint): follow Go struct copies put in an object (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2452
- fix(taint): follow returns of several Dart impls (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2454
- fix(taint): follow writes through a stored field address (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2456
- fix(taint): tag kinds in Dart too (fewer findings, Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2457
- fix(taint): follow a Go struct copy into another argument (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2459
- fix(taint): tag kinds of Go types held by an interface (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2455
- fix(taint): relate Go results through an interface (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2462
- fix(taint): follow Go puts into a slice or channel (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2463
- fix(taint): follow writes through wrapped two-result functions (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2465
- fix(taint): keep Go kind tags through append (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2464
- fix(taint): follow what a Go function takes out of a channel (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2466
- fix(taint): drop values Go defer closures never see (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2470
- fix(taint): tell appended Go elements apart by kind (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2471
- fix(taint): overwrite via a method returning its receiver (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2472
- fix(taint): keep values that unawaited Dart calls write late (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2475
- fix(callgraph): resolve calls of values received by range (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2473
- fix(taint): follow Go keyed elements past aliases (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2474
- fix(taint): keep Dart fields apart through await (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2468
- fix(taint): follow writes into listed fields of Go results (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2467
- fix(taint): follow Dart puts through a wider view (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2460
- fix(taint): follow interface writes into appended structs (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2461
- fix(model): call the reviver of Dart's jsonDecode (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2476
- fix(taint): note moved elements and walking pointers (notes only) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2469
- fix(taint): follow writes through a returned element address (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2477
- fix(taint): keep findings lost to unseen writes (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2478
- fix(taint): overwrite a field of a Go struct held by value (fewer FPs) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2482
- fix(taint): narrow Dart calls to an inherited method (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2481
- fix(dart): keep fields apart through function values (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2484
- fix(taint): keep flows through searched elements (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2483
- fix(taint): keep flows past Dart writes that run later (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2486
- fix(dart): keep list fields apart in a held object (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2487
- fix(dart): keep fields of untyped elements taken out (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2488
- fix(taint): note Go defer reads that need a panic by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2489
- fix(taint): see more Go writes of an element's key (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2490
- fix(dart): follow an awaited result and a map's or iterator's element into their fields (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2479
- fix(taint): follow appended pointer fields and forwarders (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2491
- fix(model): split element fields through Dart Future.wait (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2492
- fix(taint): see Go writes through a read element (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2494
- fix(taint): follow Go writes through a received value (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2497
- fix(dart): follow writes to a kept and returned object (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2498
- fix(dart): see late writes during an async* yield (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2500
- fix(probe): do not report work in a private sync.Pool as missing by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2501
- fix(taint): see Dart reads in closures given functions (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2503
- fix(taint): see deep writes read via an inner address (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2505
- fix(dart): follow elements taken out of untyped values (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2502
- fix(taint): say when a Dart call gives too many function values by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2507
- fix(taint): do not read a ruled-out arm at a join (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2508
- fix(taint): overwrite through a returned receiver (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2511
- fix(taint): follow a relayed branch constant (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2510
- fix(taint): follow the order of deferred calls (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2515
- fix(taint): stop at the limits inside the walks of the aliases by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2512
- fix(taint): drop own-value fallbacks for non-nil args (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2516
- fix(probe): analyse bodies without their package's own bundled rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2518
- fix(taint): end the aliases of a map of any written in a descending loop by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2522
- fix(taint): do not read k[1:] as k's constant (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2525
- fix(taint): narrow interface calls on a field's value (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2524
- fix(dart): follow a pattern that does not match (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2527
- fix(taint): keep the ways to a row write's note few by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2526
- fix(taint): narrow held-func and method-value calls (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2530
- fix(taint): fix the operand shift of function value calls (findings change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2533
- fix(taint): ask every call before a flow in a callee (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2536
- fix(cmd): show user rule file paths after a second layering by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2540
- fix(modelfile): let uses with different conditions stand together by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2541
- fix(taint): ask copy walks only what types allow (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2539
- fix(taint): keep parts a declared type lacks as one place (more notes) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2543
### Dependencies
- chore(deps): update yagihash/actions action to v0.4.2 by @renovate[bot] in https://github.com/yagihash/rivus/pull/2506
### Other changes
- ci: even out the four shards of cmd/rivus on a pull request by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2266
- ci: run the xmod combos outside the batches, which cannot load them by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2269
- refactor(cmd): split the second half out of analyzeArgs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2288
- refactor(taint): carry widened and guessed marks for dependency sinks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2286
- feat(taint): note only dependency flows widened then guessed by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2290
- test(bench): raise rivus-bench to v0.73.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2293
- refactor: lower the work of rivus's analysis of its own code by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2299
- test(cmd): analyse the Sentry pack tables as shared programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2308
- test(cmd): analyse the OTel metric and core tables as shared programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2310
- refactor: remove the calls row fields that no model file can write by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2309
- test(cmd): analyse the remaining OTel pack tables as shared programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2311
- test(cmd): analyse the remaining pack tables as shared programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2313
- test(cmd): make the Rust failure hint tests pass on any machine by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2314
- test(cmd): run more in-process analysis tests in parallel by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2317
- test(cmd): run in parallel the tests that start rivus as a child process by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2321
- test(cmd): run TestScaleSynth in parallel by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2322
- ci: rebalance the test shards of cmd/rivus from current CI times by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2323
- ci(bench): load only the measured directions in the Go combos' batches by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2331
- perf(rules): skip unused packs and repeated type matching at start by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2332
- test(taint): run the slow serial tests in parallel by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2333
- perf(cmd): make the Go standard library table only to read Go code by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2335
- test(goir): pass the load order as an argument, run tests in parallel by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2334
- perf(rules): read the shipped models and rules once in a process by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2339
- perf(rules): read the shipped files of the run's languages only by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2340
- ci(bench): move Go xmod to the dyn and async job by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2341
- refactor(model): remove fields that nothing sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2346
- refactor(model): refuse rows of flows and calls with a type by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2347
- refactor(model): check a file's values once, where the file is read by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2352
- refactor(model): refuse runs, role and shared_fields rows with a type by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2353
- perf(graph): read no more than a question needs to check the file by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2356
- perf(graphdb): index interface calls and calls with no candidate by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2357
- test(graph): check that every index flag is in the key or says why not by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2360
- perf(graphdb): reuse the prepared statements of the graph reads by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2361
- perf(graphq): read the neighbours of a level of a search at once by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2363
- ci: say why a bench job failed at the end of its log and atop its summary by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2370
- refactor(taint): walk an asserted pointer without a recursive closure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2372
- test(scalecmp): compare a package variable stored into many holders by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2374
- perf(taint): make the alias table and the global types once by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2376
- ci(self-check): loosen the gate: fail only at +50%, no approvals by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2380
- test(bench): keep entries of merged pull requests out of loosen.json by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2381
- test(taint): load once in the budget and provenance tests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2379
- docs(report): raise rivus.result only when a reader can go wrong by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2383
- test(taint): benchmark applying summaries by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2386
- perf(taint): read a chain of calls once when asking what reaches a call by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2388
- perf(taint): skip work whose answer is known when applying a summary by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2390
- perf(taint): search a held value's copies once, not for every call by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2389
- perf(taint): make no new reason record for an element no cell keeps by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2392
- test(bench): raise rivus-bench to v0.74.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2393
- test(bench): raise rivus-bench to v0.75.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2408
- test(bench): match a go or defer sink reported at the keyword by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2419
- test(rules): pin the outputs that name a user's rule files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2426
- refactor(rules): keep a user file's number in the rows of a layering by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2429
- refactor(rules): keep a user file's number in a set's names and reasons by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2431
- test(bench): raise rivus-bench to v0.76.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2433
- test(ir): regenerate the dart_thrownmoves IR to fix main's CI by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2439
- test(bench): raise rivus-bench to v0.77.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2443
- fix(taint): see Dart writes via map.values elements (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2447
- test(bench): raise rivus-bench to v0.78.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2458
- perf(taint): do not fill a closure that is only called where it is made by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2485
- refactor(cmd): split analyzeOnce to lighten the self-analysis by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2493
- feat(probe): compare the bundled Go rows with the bodies and count them by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2496
- perf(taint): read a callee's unread data once for each application by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2499
- test(bench): raise rivus-bench to v0.79.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2504
- fix(taint): keep interface-call guards over the limit (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2509
- perf(taint): add an element once to each cell of a summary's destinations by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2517
- refactor(taint): walk what a field of one made object may hold by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2521
- perf(taint): place a summary's destinations once for its elements by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2523
- ci: list the functions that grew in the self-analysis by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2528
- refactor(taint): give the path cuts the root of the place by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2531
- perf(taint): raise guardEpoch only when a reason changes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2532
- test(bench): raise rivus-bench to v0.80.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2535
- perf(taint): remember where a summary has nothing to add by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2538
- docs(skills): bring what users read up to date before the next release by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2542
- perf(taint): keep the answers of heldBehindElem for each function by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2544

## [v0.5.1](https://github.com/yagihash/rivus/compare/v0.5.0...v0.5.1) - 2026-12-28

### Features
- feat(modelfile): let used_as name the whole receiver (at: recv) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2243
- feat(taint): let moves start at a field of an argument (from: arg0.URL) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2245
- feat(taint): let moves write into a named field (to: result0.URL) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2251
- feat(modelfile): take varargN in the condition on an argument's type by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2255
### Bug Fixes
- fix(go): apply user's cancel/replacement of std calls rows to extraction by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2196
- fix(taint): note cut-off callers in a Dart dependency beside near ones by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2019
- fix(cli): say which arguments of a user's row the function does not have by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2195
- fix(modelfile): refuse a value that can never meet anything by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2197
- fix(cli): tell of a field: row that names no field of the program by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2198
- fix(modelfile): check on one varargN covers only it (findings may rise) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2199
- fix(modelfile): refuse a * in a condition that can never match by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2201
- fix(cli): tell of a moves or calls row that names nothing in the program by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2200
- fix(model): own row beats a match: implementations row; findings change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2203
- fix(cli): tell of a moves: none row that takes no flow of a read body away by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2204
- fix(sites): keep your argument-type sinks without the built-in rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2209
- fix(taint): read the body a read_anyway row keeps; findings change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2205
- fix(modelfile): refuse signature and decision in a user's file by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2211
- fix(modelfile): warn of user's model keys that change nothing by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2213
- fix(taint): note a closure a Go dependency calls without its captures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2216
- fix(cli): say which extends of yours changed nothing by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2215
- fix(modelfile): refuse a varargN check on a move to varargs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2217
- fix(cli): tell of a value_from: none that takes no source away by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2219
- fix(taint): a check on one vararg keeps the others' findings by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2218
- fix(cli): tell of an argument number of moves and calls that nothing has by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2222
- fix(cli): tell of argument numbers of value_from and callbacks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2224
- fix(taint): reach element fields in calls callbacks (adds findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2223
- fix(cli): tell of an argument of a use's condition that nothing has by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2225
- fix(models): pass elements to slices callbacks, finding more flows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2226
- fix(cli): tell of an argument number of a match: implementations row by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2228
- fix(models): give Dart list and set callbacks elements (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2227
- fix(cli): tell of a match: implementations row that no function fits by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2229
- fix(cli): tell of a marker or subtype_parameter row that finds nothing by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2232
- fix(taint): keep the forgotten-type mark across calls (findings +) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2231
- fix(packs): mark gRPC stream messages as a source (may add findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2235
- fix(go): say in analyze when the code of a marker_call is missing by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2234
- fix(models): pass keys and values apart to maps callbacks (findings change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2237
- fix(models): no xss for audio, video or PDF responses (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2238
- fix(taint): note every closure a Go dependency calls without captures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2236
- fix(taint): give Function.apply the whole list (Dart findings can grow) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2240
- fix(models): match: implementations reaches generic types (findings change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2239
- fix(models): give Dart Map callbacks key and value (findings change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2241
- fix(cli): report what a -rules file takes from what rivus ships by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2242
- fix(packs): follow otel filter and log record flows (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2246
- fix(cli): report what a user's match row loses to an own row by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2247
- fix(packs): carry sentry-go values read back (may change findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2248
- fix(packs): rows for sentry-go methods (findings may change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2249
- fix(graph): draw edges to Dart callbacks of functions with no model by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2250
- fix(packs): rows for sentry functions with none (findings may change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2252
- fix(taint): keep SDK values when code implements the member (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2244
- fix(packs): carry sentry event ids back (findings may change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2254
- fix(models): split http.NewRequest by field (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2256
- fix(packs): carry sentry hook, core and wrappers (findings may change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2258
- fix(models): report the URL in http.Client.Do errors (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2259
### Dependencies
- chore(deps): lock file maintenance by @renovate[bot] in https://github.com/yagihash/rivus/pull/2208
### Other changes
- chore: stop comments naming things that are gone by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2191
- test(modelfile): table of what each key of a user's file does by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2194
- test(bench): watch the Go shapes with their library in a dependency by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2202
- ci: run the Go tests for a change of skills/ alone by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2206
- test(bench): watch the Dart shapes whose library is a dependency by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2207
- test(modelfile): make the which-file-wins table say only what rivus does by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2210
- docs(skill): move the table of which file wins into the skill by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2212
- docs(skill): make rules.md and migrate.md say what rivus does now by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2214
- ci: even out the Go bench jobs and raise their timeout by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2220
- test(modelfile): let no key of the key table be silently dropped by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2221
- refactor(cli): keep what a run writes apart from the options by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2230
- docs(skill): match the row and notice references to what rivus does by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2233
- perf(taint): ask each distinct destination once in addsNothing by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2253
- docs(skills): say how models work inside dependencies by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2257
- docs: say that a sink inside a dependency is not looked for by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2260
- perf(packs): make the shipped rule sets once, and only those a run uses by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2261

## [v0.5.0](https://github.com/yagihash/rivus/compare/v0.4.8...v0.5.0) - 2026-12-27

### Features
- feat(modelfile): let a rule name a check of the user's own by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2146
- feat(cli): layer a user's new-format rule files with the built-in ones by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2149
- feat(cli): layer user rule files with packs added after the read by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2152
- feat(report): say what a project rule file cancels or replaces by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2154
- feat(report): say what a project rule file adds that can hide findings by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2157
- feat(modelfile): take match: implementations on a function row by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2159
- feat(cli)!: breaking: refuse old-format rules, no -deterministic-only by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2173
- feat(graph): add rivus graph places by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2184
### Bug Fixes
- fix(taint): keep a captured closure's captures when widening (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2135
- fix(taint): count self as arg0 for Rust sinks and checks via a trait by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2139
- fix(modelfile): keep the rows of a shared function in their own files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2143
- fix(modelfile): let a Dart file replace the bodies of its package by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2145
- fix(modelfile): load shelf and dart_frog beside a user's source label by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2148
- fix(modelconv): give each converted rule file its own pair names by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2155
- fix(modelfile): apply an extend whose row a flag leaves out by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2156
- fix(report): write the stubs of models coverage as a model file by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2160
- fix(cli): layer user's model files with the loaded pack list by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2172
- fix(modelfile): keep a user's use that a bundled row also says by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2182
- fix(cli): list a user's extend that meets nothing in unmatched_rules by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2183
- fix(report): name what differs in rivus diff by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2096
- fix(modelfile): count self as arg0 for rule-named Rust (findings move) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2185
- fix(modelfile): refuse recv in a rule's use of a Rust function, say arg0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2186
- fix(modelfile): warn of a used_as label that no loaded rule takes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2187
- fix(modelfile): keep a user's rule extend that says what is bundled by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2190
### Other changes
- refactor(packs): choose a pack from a profile, not from its rule set by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2136
- test(modelfile): copy the reasons written as comments in the conversion by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2138
- feat(models): commit the converted model and rule files (not read yet) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2140
- test(modelconv): convert users' rule files to the new format by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2142
- test(modelconv): convert the rule files that Go tests write as strings by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2144
- feat(models): read what rivus ships from the model files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2141
- refactor(models): remove the old-format built-in files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2147
- docs(modelfile): add precedence rows for shared names, read_anyway and type rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2150
- test(cli): read the GC percent in TestGCFloor without writing it back by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2151
- test(cli): write the rules of five CLI tests in the new format by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2153
- test: write the rule files of tests and benches in the new form by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2158
- test: delete the rule files that add no row, and their -rules flags by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2161
- test(bench): make bench and scale rules in the new form by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2162
- test(cli): pass a model file and a rule file in cmd/rivus tests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2164
- test: write the rule strings of internal tests in the new format by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2165
- test(modelfile): stop using the old rule loader in the layered-file tests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2169
- test(cli): write joined rule strings as model and rule files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2168
- test(model): build rule sets without the old reader by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2170
- test: rewrite the old rule YAML by hand in the new form by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2167
- test(cli): hand-write the remaining old rules of cmd/rivus tests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2166
- test(cli): write the rules of the CLI tests in model and rule files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2171
- docs(skill): drop old-format keys outside rules.md and models.md by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2174
- chore: remove the finished rule file conversion script by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2175
- docs(skill): write model and rule files in the new format by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2176
- docs(skill): add a table to move old-format rule files to the new one by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2177
- docs(skill): correct the self_first row of the migration table by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2179
- refactor: remove the reader of the old rule format by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2178
- feat!: remove the output fields that no rule can fill any more by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2180
- docs: stop naming removed keys and files in messages and documents by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2181
- docs(skill): make rules.md say what rivus does with rule files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2188
- docs(skill): correct the migration table and rule file notes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2189
- docs(skill): show to_pair and correct two label sentences by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2192

## [v0.4.8](https://github.com/yagihash/rivus/compare/v0.4.7...v0.4.8) - 2026-12-26

### Features
- feat(modelfile): turn a layered model file into a rule set by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2035
- feat(modelfile): turn the facts of a model file into the current form by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2044
- feat(modelfile): turn the flow keys and calls into the current form by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2045
- feat(modelfile): turn a use with one rule into a sink by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2043
- feat(modelfile): let rules take the sources that a user declares by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2054
- feat(modelfile): take what a field read gives as a source by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2058
- feat(modelfile): add reorders and shared_fields to function rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2059
- feat(modelfile): pick origin parameters with siblings on type rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2060
- feat(modelfile): read marker rows for the parameters of implementations by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2062
- feat(modelfile): read `value_from: none` for a place that is no source by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2069
- feat(sites): let a model file's field: T.F row win over its T.* row by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2074
- feat(taint): keep a named field out of a whole value's source labels by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2081
- feat(modelfile): refuse `already_checked` in value_from as not usable yet by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2070
- feat(sites): let a function row that receives a value win over broad rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2082
- feat(cli): add rivus diff to compare two analysis results by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2087
- feat(extractor/dart): check row signatures under the read-unmodeled option by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2088
- feat(cli): add rivus models heavy for expensive functions and deps by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2086
- feat(graph): store function ends and answer the enclosing function by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2092
- feat(cli): list large call cycles in rivus models heavy by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2093
- feat(probe): compare numeric_flows of model rows with -numeric by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2112
- feat(modelfile): let a bundled Rust model say read_impls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2114
- feat(modelfile): take argN... for the arguments a callback receives by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2116
### Bug Fixes
- fix(cli): close five holes in how a run at a limit is ended by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2028
- fix(modelfile): tell a file's side by its flag and refuse missed errors by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2031
- fix(cli): keep the JSON of a run stopped by -stop-memory from being lost by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2032
- fix(taint): cap the depth of summary aliases so a cycle of objects ends by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2033
- fix(cli): take the Dart SDK version from dart --version for a wrapper by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2037
- fix(probe): stop wrong "not in the body" and add promoted methods by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2036
- fix(modelfile): apply the rest of an extend that lost a pair by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2042
- fix(modelfile): list a repeated any_except of to_pair as redundant by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2047
- fix(taint): user sanitizer rows now hide more values, fewer findings by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2052
- fix(taint): no panic on a value that no instruction makes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2064
- fix(modelfile): refuse an unknown name after a dot in moves[].to by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2066
- fix(taint): more findings: read own bodies that have a model row by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2063
- fix(modelfile): refuse the store of a use a rule names by function by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2071
- fix(modelfile): say which side a file is on where a flag leaves it out by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2067
- fix(model): drop the marks of a propagator row that is taken out by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2078
- fix(modelfile): refuse bodies.default in a file without library by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2079
- fix(modelfile): reach the function row and the type row of one name by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2083
- fix(modelfile): refuse a check written with and without a caveat by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2073
- fix(extractor/dart): match a raw generic name with its bounds by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2076
- fix(sigcheck): check signatures of rows that write type arguments by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2077
- fix(modelfile): name what a flag left out in a clash it causes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2084
- fix(extractor/dart): read an empty signature as no signature by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2085
- fix(cli): return models heavy costs as a result, not through analyzeOpts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2097
- fix(packs): fill and check validator v9 rows (findings can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2094
- fix(packs): fill and check validator v10 rows (findings can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2091
- fix(packs): fill and check otel root rows (findings can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2095
- fix(packs): add and check the otel trace rows (findings can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2103
- fix(packs): fill and check sentry rows (findings can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2105
- fix(rust): read self in comparisons through a trait (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2119
- fix(taint): keep parts a whole does not read; findings can increase by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2120
- fix(taint): keep longer parts that the rest of a summary cannot read by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2123
- fix(taint): keep collected parts of a parameter; findings can increase by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2124
- fix(taint): keep nested captured values in summaries (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2127
- fix(packs): keep what otel-contrib rows dropped (findings can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2130
- fix(packs): add and check otel metric rows (findings can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2131
- fix(taint): drop a part only for a reader above it (findings can increase) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2134
- fix(packs): add and check otel sdk rows (findings can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2133
### Dependencies
- chore(deps): update songmu/tagpr action to v1.22.1 by @renovate[bot] in https://github.com/yagihash/rivus/pull/2072
### Other changes
- feat(modelfile): read the keys of facts, flows and calls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2034
- refactor(taint): add the pair of removed and added check marks (not used yet) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2040
- test(bench): raise rivus-bench to v0.68.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2041
- feat(frontend): option to read Go bodies that no model row stands for by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2039
- feat(modelfile): turn numeric_moves into numeric_flows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2046
- feat(modelfile): turn uses of several rules and pairs into sinks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2048
- feat(modelfile): let a model file name several libraries by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2050
- test(modelfile): convert the embedded files' sources and flows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2049
- feat(modelfile): let bodies name the packages it replaces by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2051
- feat(modelfile): count self as arg0 in model files of Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2053
- feat(modelfile): lower uses at parts, named and variadic arguments by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2055
- feat(modelfile): turn the conditions of a use into sink conditions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2056
- feat(modelfile): take parameters of subtype methods as sources by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2057
- feat(modelfile): turn store.read without a store into stored_data by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2061
- test(modelfile): check that no pair of row keys is dropped in silence by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2065
- test(modelfile): keep built-in escapes beside model file checks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2068
- fix(modelfile): pass FileID in tests so that main compiles again by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2075
- feat(extractor/dart): option to read Dart bodies no row stands for by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2080
- docs(cli): cut the analysis flag descriptions to one or two lines by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2090
- test(modelfile): analyse a fixed case with the converted model files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2098
- test(modelfile): copy and compare every provenance column by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2099
- refactor(cli): build the rules from one list of the run's rule sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2100
- refactor(taint): drop the unused SinkReach.Accepts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2102
- test(modelfile): convert the sinks without conditions to uses and rules by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2101
- refactor(cli): tell where a rule set came from by its kind, not its name by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2104
- chore(deps): stop Renovate from raising rivus-bench by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2106
- ci: judge the self-analysis by its work (adds_total), not the clock by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2107
- test(modelfile): convert the remaining keys of the flow rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2108
- test(modelfile): convert the calls of the flow rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2109
- ci: run the tests of a pull request in 4 shards by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2110
- refactor(modelfile): decide the origin of rows and sinks by their file by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2111
- test(modelfile): convert the fact sections of a rule file by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2113
- test(modelfile): convert the rows of sources by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2115
- test(modelfile): convert several libraries and replaced packages by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2117
- test(modelfile): convert self_first of the Rust rule files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2121
- test(modelfile): convert the bundled sanitizers to checks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2122
- test(modelfile): convert the sinks that have conditions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2125
- refactor(model): fit the rules to the program in one function by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2126
- test(modelfile): analyse the fixed cases with the converted model files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2128
- test(taint): check removed summary elements against what a caller reads by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2129
- feat(report): record where built-in models stop a value too by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2132

## [v0.4.7](https://github.com/yagihash/rivus/compare/v0.4.6...v0.4.7) - 2026-12-25

### Features
- feat(sites): find xss in io.Writer helpers per caller (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1986
- feat(cli): end a run that does not stop at its limits by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1998
- feat(report): number the findings of one source and sink with a shared flow by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2023
- feat(modelfile): layer bundled, user and flag files by a tested table by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2017
### Bug Fixes
- fix(taint): find a repeated unfilled read with a set by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1989
- fix(taint): write through a Go interface of several objects (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1992
- fix(taint): write through a Go interface in a field (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1993
- fix(cli): stop building findings at -timeout and -stop-memory by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2002
- fix(taint): follow pointers in Go struct values (findings can increase) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1996
- fix: stop writing findings at -timeout and -stop-memory (exit 4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2006
- fix(taint): note a write whose destination objects cannot be told by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2007
- fix(taint): note where a closure's captured values and writes are dropped by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2008
- fix(taint): note a lost Dart closure write where no call reaches by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2018
- fix(taint): keep or note flows Go limits dropped (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2024
- fix(taint): end typed_sql analysis; fewer flows in Dart dep recursion by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2010
- fix(cli): write no result once the last guard has begun to end a run by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2027
- fix(taint): follow Dart list and map views past 8 steps (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2025
- fix(taint): number interned strings from 1 without init() by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2015
- fix(graphdb): keep the dependency mark of a note by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2026
### Dependencies
- chore(deps): update dart-lang/setup-dart action to v1.9.0 by @renovate[bot] in https://github.com/yagihash/rivus/pull/2000
### Other changes
- test(bench): raise rivus-bench to v0.66.0 and record its new axes rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1991
- ci(ghmint): give the gate's policy a read of Actions by @yagihash in https://github.com/yagihash/rivus/pull/1997
- test(bench): rivus-bench v0.67.0, holdout per language, Go options by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1995
- ci(ghmint): add the reviewer agent's read-only policy by @yagihash in https://github.com/yagihash/rivus/pull/1999
- test(zoo): stop the atomic-box cell panicking when Pool.Get is nil by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2001
- test(bench): watch a dependency's callback-wrapping chain (wrapdep) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2003
- ci: run CI again when the base of a pull request changes by @yagihash in https://github.com/yagihash/rivus/pull/2004
- ci: do not run on an edit of the pull request by @yagihash in https://github.com/yagihash/rivus/pull/2005
- chore(ci): show the uncertainty count in the self-analysis report by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2011
- refactor(taint): decide findings from a rule table built at load by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2013
- feat(modelfile): types, loader and errors for model and rule files by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2012
- test(taint): bound how keeping unfilled reads grows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2014
- feat(model): check a row's function type against the version in use by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2020
- feat(taint): probe chosen functions and compare them with model rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2021
- refactor: keep the library facts of the analysis as data by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2022
- chore(ci): stop caching the Dart SDK and share the module cache by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/2016

## [v0.4.6](https://github.com/yagihash/rivus/compare/v0.4.5...v0.4.6) - 2026-12-24

### Features
- feat(packs): otelhttp Get/Post URLs are ssrf sinks (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1981
### Bug Fixes
- fix(dart): note closure writes that are not followed by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1977
- fix(sites): find xss on ResponseWriter as io.Writer; more findings by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1980
- fix(packs): Go Sentry/OTel rows carry errors and hub scopes (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1983
- fix(taint): carry captures of Go functional options (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1984
- fix(taint): say when a closure in a Go dependency drops a captured value by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1988
- fix(sites): fewer false xss for JSON written through a Go io.Writer by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1985
### Dependencies
- chore(deps): update actions/upload-pages-artifact action to v5.0.1 by @renovate[bot] in https://github.com/yagihash/rivus/pull/1987

## [v0.4.5](https://github.com/yagihash/rivus/compare/v0.4.4...v0.4.5) - 2026-12-24

### Features
- feat(packs): replace sentry-go's bodies; findings may change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1978
### Bug Fixes
- fix(dart): find writes of closures a call hands back (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1967
- fix(packs): carry what OTel and Sentry rows drop; findings may change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1979
### Other changes
- test(bench): pin rivus-bench v0.65.0 and watch the twice shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1974
- test: stop tests that take too much memory by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1973
- test(taint): list the limits that can drop a flow and check their notes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1976

## [v0.4.4](https://github.com/yagihash/rivus/compare/v0.4.3...v0.4.4) - 2026-12-23

### Features
- feat(packs): apply shipped packs that replace a library's bodies by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1962
- feat(packs): replace OpenTelemetry Go's bodies; findings may change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1970
### Bug Fixes
- fix(dart): copy spread elements; 7 more findings on fixture, bench ±0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1961
- fix(taint): follow writes through Go field getters (may add findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1964
- fix(dart): find flows from requests taken out of a Stream (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1965
- fix(dart): find writes through narrowed type variables (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1968
- fix(dart): find writes made through another path (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1969
- fix(dart): follow functions a dependency wraps (may add findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1966
- fix(taint): assemble findings without unfolding shared path parts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1971
- fix(taint): stop at -timeout and -stop-memory while summarizing by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1972
### Other changes
- test(bench): raise rivus-bench to v0.63.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1957
- test(bench): raise rivus-bench to v0.64.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1963

## Unreleased

### Features
- feat(packs): a shipped pack now stands for the code of Sentry for Go (github.com/getsentry/sentry-go, v0.20 to v0.50). In a project that uses it the findings and the unconfirmed parts can change; `-rules-exclude builtin:sentry-replace` reads the code as before

### Bug Fixes
- fix(packs): rows of the shipped packs for OpenTelemetry and Sentry for Go that dropped a value the library gives back now carry it, so findings may increase
- fix(taint): `-timeout`, `-func-timeout` and `-stop-memory` also stop a function while it is analysed and while its summary is made; such a function is in `summary.functions_cut` (`memory_stop` is a new value of its limit), and the run exits with code 4

## [v0.4.3](https://github.com/yagihash/rivus/compare/v0.4.2...v0.4.3) - 2026-12-23

### Bug Fixes
- fix(dart): follow handed-out singletons (findings can increase) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1949
- fix(model): match rows without type arguments to generic methods by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1951
- fix(dart): find flows from await for HttpRequest (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1953
- fix(dart): find object fields behind type parameter fields (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1956
- fix(dart): find writes to global stream controllers (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1958
- fix(taint): skip captures of Dart dependency closures (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1959
- fix(dart): find writes of closures that capture this and are passed as arguments (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1955
### Other changes
- test(cli): use rivus-dart of PATH only when built from this tree by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1952
- test(cli): keep extractor version tests from timing out under load by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1954

## [v0.4.2](https://github.com/yagihash/rivus/compare/v0.4.1...v0.4.2) - 2026-12-23

### Features
- feat(packs): bundle go/chi (more findings for projects that use chi) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1926
- feat(model): name Go variadic places; fmt.Sscanf writes (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1925
- feat(output): report checks before the sink as guarded_by (some findings become requires_review) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1927
- feat(packs): bundle go/echo (more findings for projects that use echo) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1928
- feat(report): say what leaving out bodies of the project took away by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1920
- feat(taint): note a dependency call left out over the candidate limit by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1934
- feat(output): list the functions a stopped run did not finish by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1944
### Bug Fixes
- fix(taint): no os.Stderr read-back in the writer (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1931
- fix(taint): follow captures through Dart dependencies (more Dart findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1914
- fix(taint): keep a part's flow beside a whole (more findings, 0 rows) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1932
- fix(taint): no write-back of given function values (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1933
- fix(taint): follow a Go setter that stores its parameter (more findings; two-step setters, constructors and global pointers still missed) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1915
- fix(model): apply implementation rows to interface calls (findings change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1936
- fix(taint): say that a dependency's callback call was not followed by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1941
- fix(dart): follow objects taken out by getters (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1938
- fix(taint): keep the parts a recursion returns (findings can increase) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1940
- fix(taint): say in the note that merged captures can lose flows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1943
- fix(model): method alias argN skips the receiver (findings change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1948
- fix(taint): follow writes through pointers held in ...any (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1942
### Other changes
- perf(taint): stop redoing per-call work that made the Go analysis quadratic by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1930
- test(bench): raise rivus-bench to v0.60.0 and record its Dart rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1935
- chore(scalecmp): raise the Dart heavy baseline to main's counts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1937
- test(bench): raise rivus-bench to v0.61.0, read its Dart dependency by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1939
- ci: show the total work of the self-analysis beside the base's by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1945
- chore(scalecmp): raise the Dart heavy baseline for recursive returns by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1946
- ci: compare the heavy shapes with their baseline on pull requests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1947

## [v0.4.1](https://github.com/yagihash/rivus/compare/v0.4.0...v0.4.1) - 2026-12-22

### Features
- feat(index): -ir-out keeps the IR the extractor wrote (1/2: drift check extracts once) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1818
- feat(taint): analyse again without a dependency function that a limit stopped; a work-limit stop no longer gives exit 4; findings that pass a stopped dependency function may change (exit code meaning changes) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1817
- perf(ci): the drift check extracts Dart and Rust once, not three times (2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1819
- feat(cli): -stop-memory stops the run near a memory limit and says why by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1839
- feat(output): say the peak memory of each phase and a rough split of summaries and cells by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1844
- feat(output): count the calls with no model that stop a flow by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1848
- feat(extract): say what the extraction of each language cost by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1847
- feat(model): add pure rows of the Go standard library (fewer findings through modeled calls) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1853
- feat(model): add numeric rows of the Go standard library (fewer findings through modeled calls) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1854
- feat(model): add receiver-flow rows of the Go standard library (fewer findings through modeled calls) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1855
- feat(model): add argument-flow rows of the Go standard library (fewer findings through paths and overwritten receivers) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1856
- ci: measure.yml runs one shape's sizes small to large in one job, one run at a time by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1842
- feat(dart): add -own-packages-only to leave dependencies unread by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1851
- feat(model): calls rows that call a method of an operand by name by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1852
- feat(model): recv[argN], the receiver part an argument picks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1871
- feat(go,rust): read only the project's own packages by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1879
- feat(cli): make -stop-memory act while extracting and loading by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1884
- feat(packs): bundle dart/protobuf; protobuf apps' findings change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1895
- feat(cli): suggest -k 1 when a limit stops the analysis by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1910
- feat(model): replaces_bodies lets rule rows stand for function bodies by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1912
- feat(model): replace bodies of types and project packages with models by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1919
### Bug Fixes
- fix(model): errors.As keeps the shape of the error when it is of the target's type (fewer false positives, findings decrease) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1820
- fix(taint): calls rows resolve a function given as any (more findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1850
- fix(ci): from-ci.sh writes the CI measurements block for every PR run by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1859
- fix(model): keep a validator error's values apart from its text (findings change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1860
- fix(taint): report fewer flows after a constant branch or overwrite by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1857
- fix(isolate): see cargo configurations outside the project when judging build code by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1865
- fix: say what was dropped silently; models coverage -db refuses an old db by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1867
- fix(model): report fewer flows through Rust predicate closures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1858
- fix(dart): stabilize uncertainty kinds across project directories by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1870
- fix(taint): no ssrf/redirect finding when the URL host is constant by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1873
- fix(taint): don't count a global's elements to widen (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1885
- fix(scalecmp): keep each size's result and stream rivus output by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1888
- fix(model): fmt writes only the text of an error (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1896
- fix(cli): stop at -stop-memory while the code is still being read by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1902
- fix(cli): keep the self-analysis inside its clock with -stop-memory by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1909
- fix(taint): no shape for what widen merged (self-analysis +1 finding) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1911
- fix(taint): keep Dart flows beside constant-key cells (repro 0 → 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1913
- fix(taint): assume no callback where a call gives none by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1916
- fix(dart): keep the project directory out of fingerprints and ids by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1917
- fix(cli): refuse an -allow-deps-under that is not a directory by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1921
- fix(cli): stop the version call at -stop-memory and keep read errors by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1922
- fix(cli): wait for a begun soft limit release of -stop-memory by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1923
- fix(model): refuse through_pointer on a destination it ignores by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1924
### Other changes
- fix(rust): keep the disambiguator in the names of items in an unnamed const or a block (bodies that clashed are no longer dropped; detection can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1805
- fix(packs): go.work replace read with a tab, deps_unread names modules as module by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1808
- ci: record gin of the dependency watch only, not judged (weakens a check, user's request) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1815
- feat(model): name a part of a value in a model (result[].<name>, recv.<name>) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1821
- ci: run script tests in PRs that touch the files they read by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1822
- perf(taint): keep the sorted cells in capCutMirror instead of sorting them each call by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1825
- feat(output): show where models stopped taint (summary.model_stops) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1824
- fix(cli): query -db tells "the symbol already has a sink rule" like the source query (notes only; schema 8) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1828
- feat(packs): ship the go-playground/validator v10 and v9 packs (findings can change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1826
- perf(taint): drop a duplicate addition in applySummary early by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1827
- feat(taint): bare: true on a model flow, and a bare bit on summary elements (opt-in, findings unchanged) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1830
- ci(scripts): small fixes of scripts/ci (self-check rounding, set -e message, group nesting, flake, paths coverage) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1834
- fix(taint): stop a function near its func-timeout (the clock was looked at too rarely) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1831
- docs(skills): bring rivus-usage references up to date (roles, deps_unread, kinds table) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1832
- refactor(benchcmp): keep the total row of a summary as its own kind, not the name total by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1833
- ci(measure): from-ci.sh prints the CI measurements block for the PR body by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1835
- perf(taint): keep a cell's whole writes in one small record (noteUncut) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1838
- test(scale): fixed cases of the wide, wrapper-chain and stacked shapes, with their size steps by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1837
- perf(taint): read a cut's names without splitting the path; keep sorted captured objects per closure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1836
- perf(taint): hash a summary's signature through one buffer by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1840
- feat(ir): extractors write the fields of each type (TypeInfo.Fields) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1841
- test(scale): add copy chains and a valued-fields knob to the heavy shapes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1843
- perf(taint): fold the F outputs of a full field copy into one KeepShape output by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1845
- chore(ci): run one push CI of main at a time, with one waiting by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1861
- refactor(model): type the built-in origin and treat result parts alike by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1864
- refactor(drift): decide the run mode of the drift check in one place by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1866
- chore: Dart cascade text test, Dart version comments, copyReturn allocs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1868
- test(reanalyze): cover the re-run cases and say an unreadable budget by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1869
- test(scale): use the heavy shapes of rivus-bench v0.55.0 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1863
- test(scale): show adds_total and adds_max_single_run in the ladder by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1875
- perf(taint): process each repeated expanded entry once at a call by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1874
- docs: say that a cancelled push has no self-analysis numbers by @yagihash in https://github.com/yagihash/rivus/pull/1876
- test: make tests exercise the lines they guard by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1872
- chore(deps): stop Renovate raising the Rust nightly, Dart SDK, analyzer by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1878
- perf(taint): make the closure step of a function value once by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1877
- test(scale): pin rivus-bench v0.56.0 and add the recvswap shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1880
- perf(taint): list the readers of a grown global once in commitGlobals by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1881
- perf(taint): sort only the elements a summary keeps by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1882
- perf(taint): keep the strings of specialisation keys only once by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1883
- perf(output): write the report's large lists one element at a time by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1890
- test(scale): pin rivus-bench v0.57.0 and add the ctxscc shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1889
- perf(taint): copy a global's elements into a cell only when it is read by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1891
- test(scale): add the treewalk shape to scalecmp and the fixed cases by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1892
- test(scale): compare the work of the heavy shapes in the scale watch by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1894
- test(scale): raise rivus-bench to v0.58.0 and add the hooks shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1897
- perf(taint): make one node of equal ropes that summaries keep by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1898
- feat(taint): narrow Go function-value calls of known origin (fewer findings) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1893
- perf(taint): trim the spare room of a summary's output columns by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1900
- perf(taint): grow write destinations in place instead of copying them by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1899
- perf(callgraph): do not build every CHA edge for the Go call graph by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1901
- ci: run the self-analysis for any Go change of cmd/ and internal/ by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1904
- test(bench): raise rivus-bench to v0.59.0 and record the alias axes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1905
- ci: run the self-analysis for scripts/ Go and go.mod changes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1907
- perf(taint): hold one column of elements for each content by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1903
- ci: show and warn about functions cut in the self-analysis by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1906
- refactor(callgraph): keep a copy of x/tools' vta in the repository by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1908
- perf(callgraph): no quadratic growth with many same-typed calls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1918

## [v0.4.0](https://github.com/yagihash/rivus/compare/v0.3.1...v0.4.0) - 2026-12-21

### Bug Fixes
- fix(model): refuse built-in-only runs rows in a user's rule file; check the runs kind first by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1802
### Dependencies
- chore(deps): Dart SDK 3.14.4, analyzer ^14.8.0, Rust nightly-2026-12-20 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1789
### Other changes
- refactor(taint): tidy the path code (stepReturn by kind, lazy run sites, pathRef.list once) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1784
- ci: print drift counts and programs precision to the job summary by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1787
- ci: watch budget_exhausted and func_timeouts on small programs using validator and gin by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1790
- test(scripts): read grep -q input without a pipe under pipefail by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1791
- feat(cli)!: remove the JSON index and the old flags; -graph/-taint become -db/-flow (no backwards compatibility) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1785
- feat(cli)!: write the messages that a user sees in English by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1786
- feat(taint): -pass-stats says how big the summaries are by kind of output, pass by pass by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1783
- docs: translate the repository entry points and GitHub settings to English (English 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1794
- docs: write the Pages and the scripts' messages and comments in English (2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1793
- docs(skill): write rivus-usage in English for the -db CLI (1/3: SKILL, graph, analyze) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1795
- test(cli): tidy the cmd/rivus tests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1798
- docs(skill): write rivus-usage in English for the -db CLI (2/3: output, stats) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1796
- docs(skill): write rivus-usage in English for the -db CLI (3/3: rules, models, grep-graph) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1799
- docs: translate benchcmp output and loosen.json reasons to English (English translation 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1800
- fix(cli): tidy up the -db key computation (take root, hash hook on demand, deep go:embed scope) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1801
- perf(ci): run the analyze step of the drift check as a batch (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1797
- ci: run the package tests and the script tests of go-packages at the same time by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1803
- feat(output): name the functions a limit stopped, their package and -body-replaced by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1792
- docs(cli): say which standard library bodies are analysed by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1804
- perf(dart): use the analyzer's disk cache in the bench only by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1806

## [v0.3.1](https://github.com/yagihash/rivus/compare/v0.3.0...v0.3.1) - 2026-12-21

### Bug Fixes
- fix(graphdb): sort made_at in Go, time edge_contexts, comment edge_contexts schema by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1782
### Other changes
- fix(graphdb): DB の書き読みを壊れにくくする(journal、行の食い違い、空の形) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1744
- fix(taint): フォローアップ(時計停止の数え方・flatcause・opaque writes・shared_fields と alias の併用) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1745
- test(cli): -db まわりのテストと文言の穴を塞ぐ by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1747
- test(cli): resolve -db と -index の比べを実行時間の違いで落とさない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1749
- fix(rust): rules naming a pub use re-export by its public path now match on analyze -lang (findings change) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1753
- test: name the Dart sample marks, widen comment-leak, pin the generic Rust impl name by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1757
- chore(renovate): do not pin the Dart SDK range in pubspec.yaml by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1756
- fix(rust): say a process may be left behind only when the build can run a build script or proc-macro by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1758
- fix(model): drop the atomic.Value rows that ran validator out of budget (findings through atomic.Value are missed again, with a note) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1760
- docs(cli): mark the Go-only sentences of -no-deps as Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1761
- refactor(graphdb): stop writing the make site of a closure as a call; it is the closure ref (findings unchanged) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1752
- docs(model): say how a calls row passes nothing, in the comment and in the error by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1762
- fix(model): follow-ups of the standard-package model imports (flag config_read, ioutil.TempFile sink) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1763
- test(graph): pin the edge of a closure that valuecalls cannot see to the call that runs it (G33 step 6 C2, findings unchanged) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1764
- feat(graphdb): record the calls that apply a closure and write edge_contexts from them (G33 step 6 C1, case A; findings and counters unchanged) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1767
- refactor(graphdb): move the sync*/async* consumers table to the Dart models by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1768
- refactor(model): move the Go table of what fmt, errors and sort call to runs: rows of the built-in model (findings unchanged) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1769
- refactor(graphdb): read what Dart library functions call from the rows of calls, not a Go loader by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1772
- perf(cli): hash the -db key with a few workers and list only the trees a Go load reads by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1773
- perf(cli): take the -db key's hashes from what the analysis read by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1774
- refactor(graphdb): move Rust rustStdImplicit to runs: rows, derivation to sg by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1775
- test(cli): drop clock fields from the -db / -index comparison by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1778
- refactor(taint): Step says its call and return, so alignHandedOn stops reading Desc by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1776
- refactor(taint): the path asks the run site, alignHandedOn goes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1777
- ci(self): limit summary_elems per function (50) instead of the total (193000) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1780
- refactor(taint): move the Dart names of synclisten.go to roles: rows of the models by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1779
- fix(rust): count .cargo/config, proc_macro and symlinked directories as build code by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1781
- ci: CI のジョブを減らす(1/2: sandbox-linux の行列 4→2、push でも sandbox・release-build・check-actions-security をパスで絞る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1750
- ci: CI のジョブを減らす(2/2: bench の束ねを 500 秒前後に、14 → 9 と 7 → 3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1751

## [v0.3.0](https://github.com/yagihash/rivus/compare/v0.2.1...v0.3.0) - 2026-12-20

### Features
- feat(callgraph): 文脈ごとに解いた呼び先を辺にする(calls の記録値は、見えるようになった分だけ動く。G33 手順 3、PR 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1629
- test(graphcheck): 構造の層の呼び先は流れの層にもある(structure_in_flow)を不変条件に足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1641
- feat(packs): pack を manifest でなく読んだプログラムの使用から選ぶ(検出が増える側) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1658
- feat(packs): summary.packs に使われた場所・入らなかった pack と理由・読み方を足す(欄の追加のみ) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1679
- feat(dart): rivus-bench v0.54.0 に上げ、field に持った generator・Stream を回す側に辺を出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1684
- feat(graphdb): schema 6: 辺の層と根拠(layer・basis・basis_ref)と meta の追加キー(G33 手順 6 A1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1705
- feat(graphdb): 流れの層に finding の値・パス・fingerprint・run の状態を持たせる(schema 7)(PR 1/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1726
- feat(graphdb): 流れの層に site の snippet・fingerprint と other_sources を持たせる(PR 2/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1727
- feat(graphdb): 流れの層に step の snippet と全ての note を持たせる(PR 3/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1728
- feat(graphdb): 流れの層に model と shared_state を持たせる(PR 4/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1729
- feat(graphdb): 流れの層に conditional_nodes を持たせる(PR 5/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1730
- feat(query): query -db で DB から finding を引く(PR 6/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1731
- feat(model): Go 標準パッケージの流れと pure の行を取り込む(1/3 文字列系) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1722
- feat(model): Go 標準パッケージの流れと pure の行を取り込む(2/3 ネットワーク系) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1723
- feat(model): Go 標準パッケージの流れと pure の行を取り込む(3/3 os・time・crypto ほか) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1724
- feat(model): Go の標準パッケージの sink の行をそろえる(ファイル・接続・ReverseProxy、finding の数が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1738
- feat(graph): DB の古さを確かめ、既定は断り -stale で印つきに答える(既定の振る舞いが変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1737
### Bug Fixes
- fix(graphcheck): 依存先の中の呼びも読み、bench-drift が違反の一覧を残す(出力は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1663
- fix(taint): payload_read_empty の注を読んだ Option の持ち主の下の汚れに絞る(注が減る、検出は不変) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1666
- fix(dart): 自作 Iterable・Iterator の for-in で流れが消えるのを直す(検出が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1667
- fix(go): Set 後の WriteHeader で xss の sink の条件を外さない(検出を変える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1671
- fix(graphcheck): 経路の hop を step の言う callee で見て、その先が次の step までつながることも確かめる(出力は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1670
- fix(dart): async* の辺を await for の await と yield* の位置にそろえる(1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1674
- fix(dart): generator を回す consumer の呼びに辺を付ける(2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1675
- fix(dart): 構造だけの index で未知の loop に「追っていない」を付ける(3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1676
- fix(taint): 要約の適用の途中でも時計を見て、-func-timeout と -timeout の超過を出力で言う(KI-52) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1680
- fix(taint): 本体を置き換えたライブラリの関数を値で渡したとき、その関数の行を当てる(検出結果が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1677
- fix(go): atomic.Pointer の Store/Load で流れが注なしで消えるのを直し、atomic.Value・sync.Pool のモデルを足す(検出が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1685
- fix(graph): 経路の steps を実際の呼びの順にし、testdata の Go の hop_is_edge を 0 にする(経路の steps が変わる・検出は同じ) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1699
- fix(taint): 2回目の解析が時計で止まったことを stats に数える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1698
- fix(model): config_reads の行を呼び出しのモデルとして数える(unmodeled_library_call が減り、env・フラグの結果の finding が減りうる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1706
### Other changes
- fix(cli): パターンの後ろのフラグの誤りの文言をコマンドに合わせ、-- の後ろの扱いをそろえる(#1653 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1660
- Remove cicd-sensor/cicd-sensor-action by @yagihash in https://github.com/yagihash/rivus/pull/1665
- ci: ゲートジョブ（changes、ci-ok）の runner を PUMI_SMALL_RUNNER で切り替えられるようにする by @yagihash in https://github.com/yagihash/rivus/pull/1669
- test(bench): calls の extra を構造層と流れの層に分けて数え、原因別の固定ケースを置く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1668
- fix(dart): yield* で渡す sync* の呼びの経路 hop を、本体を回すループの位置に付け替える(G33 手順 4 の PR 5) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1664
- chore(precheck): 自己解析を base との比で見張り、対象に packs・モデル・cmd/rivus を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1678
- fix(taint): パッケージ変数の閉包を別の関数から呼び、捕まえた変数に書く流れが出る(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1673
- ci: 自己解析を PR の CI で測り、base との比で見張る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1681
- ci: 解析を変える PR の CI でも combos を測る(precheck を必須から外す) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1682
- chore(precheck): 手元の bench はマシン全体で 1 本ずつ、コア数に上限 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1683
- feat(callgraph): Stream.listen の登録を ref の辺で出し、sync な StreamController の add に流れの層の辺を足す(G33 手順 4 PR 3、minor) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1672
- chore(debt): 特例の台帳の範囲に internal/graphdb と cmd/rivus を足し、consumers と analyze_handedon を特例の部品にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1687
- fix(cli): alignHandedOn は outer の return で終わる範囲だけ省き、hop は呼びごとのループに付ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1686
- ci: 自己解析の見張りが base なしで黙って外れるのと、言語が空でも combos を走らせるのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1690
- ci: 自己解析の承認を PR ごとのファイルに移す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1691
- test(bench): programs の extra_context 消失と counts() の切り捨てを直し、drift に structure_in_flow を明示 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1692
- fix(taint): 本体の無い関数値の写しで、calls の行ごとに結果を分け、書き込みを写す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1689
- chore: CLAUDE.md を CI の事実だけにし、precheck を rivus から消す (PR 1/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1694
- chore: コメントのゴール・PR の番号と決めた日付を、なぜの説明に書き換える (PR 2/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1695
- chore: 進め方の言葉で付けたテスト・サンプルの名前を、中身の名前にする (PR 3/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1696
- ci: コメントのゴール・タスクの番号と決めた日付を見つける検査を足す (PR 4/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1697
- fix(packs): manifest と member の symlink を -C の内側で確かめ、外へ出る members を deps_unread に出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1693
- feat(callgraph): Go でも、エンジンが解いた closure の callee を流れの層の辺として足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1688
- chore(renovate): drop the rules now in the shared preset by @yagihash in https://github.com/yagihash/rivus/pull/1701
- test: Rust の extern crate の別名の固定ケースと、graph の hint が依存の呼びを数えないことのテスト by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1703
- fix(rules): dart_frog の siblings の follow-up(int.parse のケース、ラベル順に依らない重複判定、pattern の読み込み時の型) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1702
- fix(rust): catch_unwind の model と AssertUnwindSafe の読みを足し、combos の try の uncertain_miss 66 行を match にする(検出結果が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1700
- perf(taint): walkChain の seen をスタックに置く(検出と仕事量は同じ) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1704
- fix(cli): -no-deps が読む範囲はパターンだと、ヘルプと skill に書く(KI-56) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1707
- feat(graphdb): findings・finding_steps・uncertainties のテーブルと書き出し(G33 手順 6 A2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1708
- fix(graphcheck): registeredBy が graph callees --refs の失敗を捨てないようにし、流れの層のない graph の implicit_callee_unknown を確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1710
- fix(graphdb): field の getter・setter の呼びによる見逃しと reached の nil の確かめ(Dart の calls が増えうる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1709
- fix(taint): 本体の無い関数値の写しで、呼ぶ前から operand にあった流れまで宛先に写さない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1711
- feat(graphdb): DB の作り直しを一時ファイル+rename にし、中身を決まった順に(G33 手順 6 A3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1712
- fix(packs): deps_unread の名前を印字できる形に、go.work の replace を deps_unread に by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1713
- refactor(taint): call かどうかを step の種類で決め、trace が lead も返す形にまとめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1715
- fix(taint): 2 回目の解析が時計で止まった関数にも uncertainty を出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1714
- feat(index): index -flow -db が findings も書く(JSON の index は残す)(G33 手順 6 A4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1717
- perf(taint): collectIdx の割り当てを減らす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1718
- refactor(benchcmp): calls の baseline の has* の組を 1 つの型にし、作れない状態を無くす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1716
- docs+ci: self-check の注記に base の後の main の変更を書き、CLAUDE.md を今の形に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1719
- test(bench): TestScaleSynth の量をログと job summary に出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1721
- chore: 進め方の番号の見出しとファイル名を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1720
- test(rust): extern crate の別名のもとで、型引数つきの impl メソッド名が見逃されないことを固定する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1725
- feat(taint): io.Pipe の書き手から読み手への流れを追う by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1732
- perf(taint): newElemSeen の map を再利用する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1733
- feat(resolve): resolve -db で DB から引く(G33 手順 6 B2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1734
- feat(query): 流れの層が無い DB に流れの問いをしたら、案内つきで断る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1736
- chore(lint): internal/taint と internal/valuecalls を staticcheck の対象に戻す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1735
- feat(model): flag.Args・flag.Float64・flag.Uint を config_reads に足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1739
- fix(model): Go の標準パッケージのエスケープ関数の sanitizer を、効く文脈と効かない文脈で書き直す(JSEscapeString ほか、注が付く) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1740
- refactor(graphcheck): ずれの検査の流れの層を index -flow -db で作る(G33 手順 6 E1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1742
- docs(skill): DB の作り方・引き方(index -flow -db、analyze -db、query -db、resolve -db)を skill に書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1743
- refactor(ci): scripts と CI を JSON の index から DB に移す(G33 手順 6 E1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1741

## [v0.2.1](https://github.com/yagihash/rivus/compare/v0.2.0...v0.2.1) - 2026-12-19

### Features
- feat(callgraph): 関数値の注入を FuncValues に集め、グラフに流れの層の印を付ける(結果は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1628
### Bug Fixes
- fix(precheck): -t の打ち切りと signal で cell を process group ごと止め、precheck_test.sh の不足を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1659
### Other changes
- test(sites): named が合わない呼びを条件で外した数に入れないテストと、変数の覆い隠しの直し by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1650
- docs(rules): 同梱の pack を足す基準とフラグの使い方を rules.md に書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1649
- fix(cli): パターンの後ろのフラグを使い方の誤りにする(KI-60) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1653
- fix(rules): config_reads が origin・rationale を受けるようにし、config_read の説明を動きに合わせる(KI-59) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1654
- fix(packs): 依存の読み取りの follow-up(go.work だけの project で自動の pack が入り finding が増えうる、下の階層の go.mod、Cargo の symlink、models versions の builtin:) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1652
- ci: paths filter の workflows に arbitre の設定ファイルを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1655
- chore(precheck): precheck を cell ごとに分けて回せるようにする(-only / -t) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1656
- fix(cli): 入っていない pack の category を -categories・-skip-categories に渡しても誤りにしない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1657
- test(cli): 空の analyze と sites の出力を resolve -bookmarks に渡す e2e テストを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1661

## [v0.2.0](https://github.com/yagihash/rivus/compare/v0.1.14...v0.2.0) - 2026-12-19

### Features
- bench: combos の try の向き(TRY-a)を benchcmp で測る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1614
- feat(rules): 何にも当たらなかった -rules の rule を出力で言う(summary.unmatched_rules) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1615
- refactor(rules): 依存にあるときだけ入る同梱の pack の仕組みを足す(1/3、pack は 0 個・検出は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1624
### Bug Fixes
- fix(callgraph): 追っていない呼び出しを「候補なし」と言わない(minor: unresolved の値と frontier.reason) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1609
- fix(dart): export で公開した名前で書いた rule も当てる(定義の場所の名前に読み替える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1618
- fix(sites): 条件で外した sink の数え方の follow-up(resolveNamed の後、位置ゼロの呼び) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1623
- fix(callgraph): 未解決の呼びの hint を project の呼びだけで数える、Rust の即時閉包の固定ケース、no_callee の説明(#1609 follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1625
- fix(taint): spec の解析で関数値の候補を seed に合うものだけにし、N² 回の要約の適用を N にする(意味の変更: finding が減る向き、KI-51) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1640
- fix(model): json.Marshal などを xss の sanitizer から外し文脈で決まる注つきで出す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1627
### Dependencies
- chore: rivus-bench を v0.52.0 に上げる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1608
- chore(deps): replace actions/attest-build-provenance action with actions/attest v4.2.2 by @renovate[bot] in https://github.com/yagihash/rivus/pull/1631
- chore(deps): update dependency test to ^1.34.0 by @renovate[bot] in https://github.com/yagihash/rivus/pull/1635
- fix(deps): update golang.org/x packages by @renovate[bot] in https://github.com/yagihash/rivus/pull/1637
- fix(deps): update module modernc.org/sqlite to v1.64.0 by @renovate[bot] in https://github.com/yagihash/rivus/pull/1639
- chore(deps): update github actions by @renovate[bot] in https://github.com/yagihash/rivus/pull/1633
### Other changes
- ci: PR 用 shard で重い5テストの割り当てを CI の時間で見直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1612
- perf(taint): summary の適用で鎖の比べを安くする(#1578 の出し直し、検出と仕事量は同じ) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1607
- fix(sites): site の ID を内容から作り、query -sink の二重と resolve の誤った付け替えを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1610
- bench: std の xss の判定を rivus と比べる数を出す(00895 の続き) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1613
- test(dart): 本体が pub get 済みで入れ子の pubspec だけ未のときの固定ケース(#1587 の続き) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1616
- chore(taint-debt): コメントの並びを出力に合わせ、loosen の空のキーを弾く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1619
- test(callgraph): index と analyze のずれを測る不変条件の検査と記録値(検出と出力は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1622
- fix(precheck): base の baselines の取り出し失敗を一度やり直し、理由を残す(#1599 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1620
- fix(rules): dart_frog の siblings の source を routes/ の onRequest に絞り、重複を除く(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1621
- ci: index と analyze のずれの bench 全体の記録値を、中核やグラフを触る PR と main で回す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1626
- chore(rust): レビューの follow-up(extern crate の別名の固定ケース、is_std_crate を 1 つに、mem::swap のコメント、serde_json::to_writer の確かめ) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1617
- ci: actions/attest-build-provenance を actions/attest に置き換える by @yagihash in https://github.com/yagihash/rivus/pull/1638
- refactor(rules): Go の framework の yaml を同梱の pack に移す(00910 の PR 2、依存に無いと入らない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1630
- ci: check-actions-security を v0.4.0（arbitre）に上げる by @yagihash in https://github.com/yagihash/rivus/pull/1642
- refactor(rules): Dart の framework の yaml を同梱の pack に移す(検出は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1644
- chore(bench): 使われていない loosen.json の entry を消す(#1607 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1643
- fix(rules): -rules の照合の /v* を major だけに揃え、Go のケースと Dart の公開名の説明を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1647
- refactor(rules): Rust の framework の yaml を同梱の pack に移す(00910 の PR 2、検出は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1648
- chore(bench): benchcmp と ci のスクリプトの follow-up(xssRows のテスト、try-rethrow-q の並び、blob の終了コード、drift の対象) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1646
- fix(resolve): ResolveSchemaVersion を /2 に上げ、空の analyze の出力を bookmark 0 件として読む(出力の schema_version が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1645

## [v0.1.14](https://github.com/yagihash/rivus/compare/v0.1.13...v0.1.14) - 2026-12-18

### Features
- feat(output): 条件で外した sink の数を summary に言語・カテゴリ・条件ごとに出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1604
### Bug Fixes
- perf(valuecalls): Rc/Arc の clone・deref を辿り、Fn::call の候補の膨らみ(chain-local-3 の func_timeout)を止める by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1601
- fix(rust): extern crate・名前の変更・pub use で見逃していた流れが出る(finding の経路の名前が定義の場所の名前になる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1585
- fix(rust): #1585 で増えた zoo-rust の silent_miss を 3/34 に戻す(drop・LazyLock の static・箱の関数値の呼び・macro の hit) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1596
### Other changes
- fix(taint): capMirror の前に Loc を整列し、cmpRootValue に Const を入れない理由を書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1597
- fix(model): 受け手を書き換える Rust std 関数のモデルを「引数→受け手」に直す(PathBuf::push などの見逃し・検出結果が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1599
- chore: taint-debt.sh に loosen.json の件数(返す予定の借り)を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1602
- ci: precheck の自己解析の段は summary_elems とテストの失敗だけで止め、時間は警告にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1603
- test: レビューの follow-up(callbackparams、zerocand の vet、finalsetter の mixin、irssa の昇格、案内の固定ケース) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1606

## [v0.1.13](https://github.com/yagihash/rivus/compare/v0.1.12...v0.1.13) - 2026-12-18

### Features
- feat: rule の公開のパスの名前を、IR の別名で定義の場所の名前に読み替える(検出結果は変わらない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1583
- feat(taint): 見え方が 1 通りの std のモデルで形を保つ same_shape を足す(Rust の宣言。検出は変わらない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1582
- feat(rules): Go で Content-Type を定数で Set した応答と json.Marshal の出力を xss にしない(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1589
- feat(rules): dart_frog の source と応答の sink を足す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1590
- feat(rules): Dart の SQL ドライバの sql_injection の sink を足す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1592
### Bug Fixes
- feat(rules): Dart で Content-Type が HTML にならない定数の応答は xss の sink にしない(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1576
- revert: #1578 を戻す(main の TestSelfAnalysisConverges が時間切れになったため、main を緑に戻す) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1586
- fix(taint): flat のモデルが置いた引数の taint の読みの意味を直す(Rust の holdout の memfs で検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1572
- test: 上書きされた組のキーが定数キーにならないことを固定ケースで確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1591
### Other changes
- test: 守りの重なる2つのテストを消し、何も確かめない計測を go test から外す (PR 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1567
- test: 出力を固定していたテストを、守る性質だけを確かめる形に書き換える (PR 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1568
- test: accept の基準の解析を同じ入力のテストで1回にする (PR 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1569
- fix(cli): 読めなかったパッケージがあるのに exit 0・incomplete false になるのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1570
- test: rust-flow の抽出を、5つのテストで1回にする(1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1573
- test: Dart のサンプルと synclisten の抽出・解析を1回にする(2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1574
- test: graph_rust* と builtin の準備を共通の関数にする(3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1575
- fix(dart): final のフィールドと同名の setter で A.name= が二重に定義されて落ちるのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1577
- perf(taint): summary の適用で鎖の比べと走査を安くし、call の中で期限を確かめる(KI-27) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1578
- fix(cli): package_config.json の無い Dart で incomplete にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1587
- test: CI にテストごとの時間の上位を出す(G32-5 手順 1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1580
- test: irssa の RivusItself が読む先を絞る(G32-5 候補 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1581
- test: メモリ限度のテストの解析を減らす(G32-5 候補 5) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1584
- fix(rust): 古い proc-macro2 と合わない Cargo.lock で落ちたときの案内を正しくする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1588
- refactor: taint と valuecalls の言語の判定を ir.LangOf に 1 本化する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1593
- chore: rivus-bench を v0.51.0 に上げる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1579
- ci: summary の量を変えうる変更の precheck に自己解析の時間と summary_elems を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1594
- test: TestRustFlowSyntaxes のメッセージの数を判定と内訳に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1595

## [v0.1.12](https://github.com/yagihash/rivus/compare/v0.1.11...v0.1.12) - 2026-12-17

### Features
- feat: Rust でも定数の引数で呼び先を解析し直し、通らない腕を刈る(検出が変わる: dispatch--macro-item と dispatch--derive の対照の誤検出が消える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1446
- feat: Rust の Index::index が返す要素の field の読みにも container_element_imprecision の印を付ける(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1464
- feat: Rust の map を定数キーの組の配列から作るとき、値をキーごとのセルに入れる(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1469
- feat: Rust の Box::new で箱の構造体の &mut のフィールドの先を引き継ぐ(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1481
- feat: Rust で &mut を持つ構造体を Vec・配列・push の要素にしたとき、そのフィールドの先への書きを追う(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1482
- feat: Rust で関数をまたいで返った struct の兄弟の Rc の clone の別名を返し、repo の 5 行を見つける(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1487
- feat: Dart の for が読むレコードの要素にキーごとのセルを使う(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1488
- feat: Rust で局所・引数の Vec の要素の関数値も呼び先にたどる(検出が変わる、G29 組 B(a)) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1489
- feat(bench): programs と axes の rows.tsv に注の場所と dynamic_dispatch の候補の列を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1495
- feat: Dart の添字・キーを定数に畳める式にまで広げ、要素のセルを付ける(検出の注が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1501
- feat!: 候補が 1 件の dynamic_dispatch の注を外し、concurrency の注を reference_notes に分ける(検出の注が変わる・go/repo の false_positive が 1 行増える・minor) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1502
- feat: 読まれないパッケージ変数への書き込みを要約から落とす(uncertainties が減る: scc 52→0、all 54→2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1524
- feat: Rust で struct のフィールドの Vec の要素が持つ Rc の clone を元の別名にする(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1525
- feat: Rust で move でない閉包が参照で捕えた Rc の clone への書き込みを元の Rc に届ける(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1526
- feat: Rust の lookup(find・miss)の要素をキー付き要素セルで区別する(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1528
### Bug Fixes
- feat: Rust でも定数の分岐を刈る(match の文字列 pattern、検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1442
- fix: Rust の iter_mut().enumerate() の組の 2 番目に元の反復子の別名を渡す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1441
- fix: Rust の numeric_stop を行に結び付け、silent_miss を uncertain_miss に移す(検出は不変) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1444
- fix: Rust: 組を値に持つ map の iter_mut で 1 欄を書くと他の欄の読みに出る誤検出を直す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1453
- fix: Dart の map の定数キーを copy ごしに読み、lookup の ctrl を区別する(検出が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1462
- fix: decorator の fold で budget に当たり incomplete になるのを直す(捕えた閉包の path の繰り返しを切る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1466
- fix: benchcmp が Dart の部品(part of)に import を付けて unread にするのを直す(programs の測り) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1468
- fix: Rust で struct のフィールドに入れた Rc の clone を元と同じ cell として書き・読みする(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1475
- fix: Rust の Box<dyn Fn> ミドルウェア(閉包を返す閉包)の呼び先の流れを追う(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1474
- feat: Go の定数キーで分岐するキー欄のある要素にキーごとのセルを使う(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1476
- fix: aliasHeld の結果を整列し、Rust の出力が実行ごとに変わるのを直す(出力を決まった形にする) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1478
- fix: Rust: ジェネリックな箱の関数値の Fn 呼びに RecvBox を付ける(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1480
- fix: Rust の &mut Box の FnMut の箱の呼びにも RecvBox を付け、new<F> の閉包の捕えた値の見逃しを直す(検出が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1486
- feat: Rust で Option の中身の読みで空になる引数の taint に注を出し、黙った見逃しを注つきの見逃しにする(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1494
- fix(dart): `~` の畳みを VM と web が一致する範囲に限り、深さで切れた null を memo しない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1510
- fix(dart): constint の & | ^ << >> の畳みを VM と web が一致する範囲に限る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1513
- revert: #1524(読まれないパッケージ変数への書き込みを要約から落とす)を戻す(main の TestSelfAnalysisConverges の時間切れ) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1527
- fix: Dart の map・添字・append のキー引数の再解析をやめ、規模の見張りを線形に戻す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1534
- perf(taint): guardsOfChain の近道と seen の配列化で rust-nest を n² に戻す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1536
- fix(rust): 抽出に要る rust-std が無いときの案内を、使っている toolchain に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1540
- fix: Rust の toolchain の案内に選んだ target を出し、rust-std の基準をそろえる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1551
- fix(scripts): precheck.sh で相対の PUB_CACHE を絶対パスにする cd が CDPATH の出力を混ぜないようにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1559
- fix: aliasHeld の整列の鍵 cmpRootValue を全順序にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1555
### Dependencies
- chore: rivus-bench を v0.45.0 に上げる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1443
- chore: rivus-bench を v0.49.0 に上げる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1532
### Other changes
- docs: rustdrop.go のコメントの段落の順と番号をそろえる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1438
- refactor: mayWriteKey のメモを辿り全体が false で終わったときだけにまとめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1439
- docs: rust-std.yaml の new_lower_hex のコメントを書式ごとの長さに合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1445
- test: Rust の bool 定数の if false / if true が刈られることを確かめる単体テストを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1449
- docs: Rust の numeric_stop を経路の行に付けない理由をコメントに書く(出力は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1447
- docs: benchcmp の doc.go から時点の行数を外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1450
- feat: Dart の既定の深さを /cap: のないパスだけ 4・* を数えない形にする(検出が変わる: axes depth 16→32/54) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1448
- fix: Rust: iter_mut().enumerate() に skip・filter などを重ねても別名を渡し、zoo の vuln3 の見逃しを直す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1454
- test: Dart の fieldPrefix が -k を明示しても * を越えて続くことをテストで固定する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1455
- fix: Rust: Iterator::by_ref と step_by に元の反復子の別名を付ける(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1456
- docs: optionPayloadFree のコメントに効く範囲(Some.0 で始まる Rust の経路全般)を書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1457
- test: Rust の zoo に iter_mut().step_by の decoy を足し、decoy4 の変数名を分ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1458
- fix: analyze の -help-all で -k・-dep-k の既定値が二重に出るのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1451
- refactor: 定数がどの分岐も刈らない呼びでは spec を作らず一般の要約を使う(出力は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1460
- fix: Rust: for が &mut IterMut を回す形の見逃しを rust-std.yaml のモデル 6 行で直す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1459
- chore: rivus-bench を v0.46.0 に上げる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1461
- docs: 印が無いことを見るループのコメントに slot_const の理由を書き足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1465
- chore: rivus-bench を v0.47.0 に上げる(Go の memfs holdout) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1463
- chore: rivus-bench を v0.48.0 に上げる(Dart・Rust の memfs) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1467
- docs: benchcmp の copyProgram の doc に Dart の部品(part of)の例外を書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1470
- feat: Rust の Vec の要素の読みの印から field 越しの定数添字の例外を外す(検出が変わる: axes 8 行・std 5 行が match→match_caveat) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1471
- fix: benchcmp の dartIsPart を入れ子のブロックコメントを数える走査にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1472
- perf: 要約の適用のキャッシュの古さの確かめを軽くする(出力は変わらない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1473
- feat: Go でキーが引数の検索関数の要素読みに、呼び側の定数のセルを使う(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1477
- test: Go のキー付き要素セルの除外と同じキーが 2 要素あるリテラルの固定ケースを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1479
- docs: keyedelem/scope.go のコメント 2 か所を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1484
- test: キャッシュなしの DiskSource でもジェネリックな箱の Fn 呼びに RecvBox が残ることを確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1483
- test: aliasHeld の整列なしで安定性テストが落ちることを確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1485
- feat: Rust の Box::new が &mut を持つ struct の先を持つようにする(検出が変わる。pipeline の 14 行はこの PR では動かない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1490
- feat: analyze -v の段の時間を強制 GC 抜きにし、valuecalls・callgraph を分け、ピーク等を出す(出力を足すだけ、patch) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1493
- fix: valuecalls の paramWith の最後の引数をクロージャから elems bool にし、#1489 で膨らんだ rivus 自身の解析を元に戻す(動きは変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1496
- docs: router の形を深さ 3 で解かない理由を valuecalls のコメントに書く(出力は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1497
- test: TestDeterministicDogfood を 1 回の実行にし、「rivus 自身が時間内に収束する」に変える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1498
- test: testdata/go 全体を 2 回解析して出力全体を比べる決定性テストを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1499
- feat(bench): combos の行にも caveat_places と dispatch_candidates の列を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1500
- test(benchcmp): rows.tsv の caveat_places・dispatch_candidates を結果 JSON から見るテストを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1504
- test: 再帰のまとまりが閉包を補助関数に渡して呼ぶ形を TestScaleSynth に足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1503
- docs: concurrency の注が全体の uncertainties にも出ることを output.md に反映する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1506
- chore(bench): Dart の combos の dyn/dynamic-call のベースラインを良くなった数に更新する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1507
- fix: analyze -v の段の時間の小さな直し by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1505
- feat(bench): data_dependent の対照を別の列で数える(検出は変わらない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1508
- test: TestDeterministicWideLevel で -workers 1 と 16 の出力も比べる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1509
- test: TestSelfAnalysisConverges の失敗時の表示で、欠けた largest_summary を空として出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1511
- refactor(goscalegen): visitor の形の登録を scaleShapes の 1 か所にまとめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1512
- test: statsShown の omitempty でない欄が欠けたときの文言を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1515
- test: determinism_test.go の文字列連結を 1 つのリテラルにまとめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1516
- perf: 外に出ない閉包の alias を言わず visitor の環の解き直しを減らす(検出は不変、-v の summary_elems は動く) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1514
- docs: TestScaleSynth のコメントの所要時間を実測に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1517
- docs: const 変数の畳みが VM の値であることを constint.dart のコメントに残す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1519
- feat: Rust の callee が受けた &mut Vec<要素> を iter_mut で辿る(検出が変わる: pipeline の 14 行が見つかり、対照 15 行が不確かになる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1518
- test: 外に出る閉包が捕まえた値に書く流れを固定ケースで押さえる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1520
- test: TestScaleSynth の古くなった期待値を今の main に合わせ、長いコメント行を折り返す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1521
- feat: Rust で Vec に入れた Rc の clone を元の Rc と同じ cell として書き・読みする(検出が変わる、G29 組 C1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1523
- test: goscalegen に「実装が書く未読のグローバル」の形(visitorsrc)を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1522
- bench: programs の基準に uncertain_false_positive と uncertain_miss を載せ、増えたら落とす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1529
- bench: programs の summary に精度・検出率・注なし・誤検出の理由別・mixed_at 別を出し、holdout を別の行で並べる(検出は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1530
- test: 定数の copy を鍵にした Dart の lookup と、再代入された変数の鍵が任意キーのままであることを固定する(出力は変わらない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1531
- feat: internal/taint の借金の数を出す scripts/taint-debt.sh を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1533
- fix(dart): try の中の dynamic なメソッド呼びで IR の検査に落ちる(exit 1)のを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1535
- test: capRepeatCut の切る・切らないの境目の表テストを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1537
- chore: staticcheck を CI に足す(版を固定、小さい指摘は直す) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1538
- chore: rivus-bench を v0.50.0 に上げる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1539
- test: TestPassStatsSummarySizes の入力を軽くする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1542
- fix: rewrite-formula.sh で版を上げるとき formula の revision の行も外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1543
- test: 決定性のテストの重なりを減らす(CuratedGo と PassStats を 1 つに、繰り返しを 2 回に) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1545
- feat: flat 出力の原因別の診断と別の欄が汚れる再現の記録 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1541
- test: scripts のテストと注釈の小さな直し(レビューの follow-up 5 件) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1546
- test: テストが対話の問いで止まらないようにし、precheck の pub cache を写し、Dart のキー引数の固定ケースを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1547
- test: Rust の定数でないキーの組の流れが残ることを固定し、literalPairKeys の上書きを扱う by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1544
- test: goir の accept 系で基準の IR を共有する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1548
- docs: rust_flow_test.go の rc_field_alias.rs の説明に rc_local_clone と rc_move_in を書き足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1550
- test: テストと道具の follow-up(precheck の後始末・pub cache の写し・noInput・コメント) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1552
- docs: skills の output.md に -pass-stats の flat_outputs、flat_causes、flat を書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1554
- refactor: internal/taint の未使用の touchesPath を消し、touchesPathIdx に一本化する(出力は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1549
- chore: staticcheck の file-ignore を行ごとに絞り、Linux の extractRustSandboxed を消す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1553
- test: rust_toolchain_test.go のアサーションと捨てた誤りを直し、rust-std の判定の一致を確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1556
- fix(scripts): precheck.sh の pub_cache_copy で相対パスの PUB_CACHE のリンクが壊れるのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1557
- test: rust_toolchain_agree_test.go で toolchain の段より前の失敗を ok と読まないようにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1558
- test: extractorAcceptsToolchain を、toolchain の検査を越えた出力を肯定的に確かめる形にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1561
- fix(taint): 上限で打ち切る mirror と capCutMirror の前に Loc を整列する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1562
- fix(scripts): lib.sh の ROOT を求める cd が CDPATH の影響を受けないようにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1560
- fix(scripts): 素の $(cd ... && pwd) を CDPATH の影響を受けない形にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1564
- test: cargo を起動できなかった場合を toolchain 判定の表に足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1565

## [v0.1.11](https://github.com/yagihash/rivus/compare/v0.1.10...v0.1.11) - 2026-12-15

### Features
- feat: OnceLock::get_or_init の model と callbacks の harness を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1365
- feat: Rust で別 crate の関数に渡した閉包を、その中の閉包の呼びの候補に足す(検出が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1382
- feat: Go の呼び出しの定数キーを callee に渡して解析し直す(go-curated の @fp 3 行が静かに) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1388
- feat: Go の線形検索が返す添字を定数キーごとのセルにする(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1392
- feat: Rust の BTreeMap の get_mut・values_mut・iter_mut に別名のモデルを足す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1403
- feat: benchcmp に rivus-bench の codegen の集合を読ませ、CI で測る(コード生成とマクロ) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1420
- feat: Rust の Vec の添字の読みに container_element_imprecision の印を付ける(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1417
- feat: Pages に codegen(コード生成とマクロ)の集合の節を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1422
### Bug Fixes
- fix: Dart の抽出器の照合を 1 か所にし scale-watch.sh も通す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1364
- fix: scale-watch.sh の Dart 抽出器の選び方を dart-extractor.sh の 1 か所にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1368
- fix: TestDeterministicDogfood が実際に比較するよう -dep-depth 1 で解析する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1372
- fix: Rust follow-up をまとめて直す(検出が変わる: 閉包の unknown の絞り込み、HashMap::from の恒等変換、get_mut 後の move) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1374
- fix: Dart で深さの上限を上げても eventbus の流れが消えないようにする(elemHeld の別経路) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1376
- fix: 関数が返す大域の番地への書き込みが大域に届かない見逃しを直す(Go と Rust、検出が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1377
- fix: copiedOnly の onlyContainerNotes の緩めと固定ケースを戻し、Go の programs の control_ok を 30・1 に戻す(Go の見つかる数が動く) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1380
- feat: benchcmp の programs を列まで比べ rows.tsv に axis 等を足す(plugins の control_ok が dart・rust で 1→3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1383
- fix: Dart の combo--alias-elem-pop の silent_miss 2 行を直す(add したオブジェクトを removeLast・添字で書くと届く) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1397
- fix: Go の引数の指す先への上書きを、同じブロックの読みで強い更新にする(検出が変わる: 偽の経路が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1399
- fix: Rust の Rc<RefCell> を入れ物に置く形の silent_miss 2 件を直す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1400
- fix: Rust の enum・Option・タプルの drop glue の implicit_no_edge を extra を増やさずに直す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1402
- fix: Rust の抽出器でポインタに着くフィールドの連鎖の局所をセルにする(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1405
- fix: 64 超の variant・負の discriminant の enum の drop の辺を落とさない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1409
- fix: 引数の強い更新で OpUnsupported を書き込みに数え、locs が不完全なときは強い更新をしない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1413
- fix: Rust の Mutex・RwLock・unwrap に keep_shape を足す(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1412
- fix: Rust の iter_mut の組の 2 番目を値の別名にする(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1424
- fix: Pages の codegen の call の表を programs にそろえ、codegen.json の型を入口で確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1426
- fix: Rust の Vec の添字の読みの string にも container_element_imprecision の印を付ける(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1429
### Dependencies
- chore: rivus-bench を v0.42.0 に上げる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1354
- chore: rivus-bench を v0.44.0 に上げる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1415
### Other changes
- test: GC の床と elemTrunc/capMods のテストの follow-up by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1359
- ci: PR の成果物 upload の失敗でジョブを落とさない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1356
- feat: -dep-depth で深い依存の本体を読まない指定を足し、TestGCPRows で使う by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1358
- ci: bench-combos の小さいセルを束ねてジョブ数を減らす(測る内容・ratchet は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1355
- chore: CI とベンチのスクリプトのレビュー follow-up(pipefail・precheck・benchcmp ビルド共有・maxRSSKB) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1360
- ci: bench-flow-default の小さいセルを束ねてジョブ数を 12 から 8 にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1362
- fix: -dep-depth の深さ 0 を gossa のプロジェクト判定と共有し、-lang で Go の有無を見る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1363
- test: bench-combos の各方向の upload ステップと方向名の部分一致を pages-artifacts_test.sh で確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1367
- ci: test を 5 シャードにして TestDeterministicDogfood を別にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1366
- fix: default_groups の Broken pipe で script-tests が落ちるのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1369
- fix: default_groups の have を local にし、pipefail の静的検査に grep -q の型を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1370
- fix: bench-flow.sh の Dart の抽出器の選び方を dart-extractor.sh に任せる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1371
- fix: pipefail の静的検査に grep の型と行末コメントの扱いを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1373
- fix: Dart の型の違う比較(flag == 1)が呼びの定数 true で真と決まる誤りを直す(検出結果が変わりうる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1375
- docs: shard.sh のコメントから時点の数値を外し、ci.yml の shard 2 の記述を実測に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1378
- fix: Rust でも関数の要約が別名を言うようにし、drop_scrutinee.rs の 2 つの見逃しを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1379
- fix: pipefail の静的検査 pipe_closers の取りこぼしと誤検出を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1381
- docs: summary_apply.go のコメントから時点の数を外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1384
- fix: runsHeldClosures の届かない DoubleEndedIterator の項目を外し、HashMap::from の固定ケースを足す(検出は変わらない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1385
- ci: bench のジョブを本体5分以内の8ジョブへ詰め直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1386
- feat: Rust で、返された閉包の中の呼びの候補を、環境を作った呼びが渡した閉包に絞る(検出が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1387
- refactor: 言語を型 ir.Lang にし、guards で Dart の bool と int の比較を決める(検出が変わりうる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1389
- ci: test を PR では 3 シャード、main では 5 シャードで回す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1390
- ci: ジョブ script-tests を go-packages に統合する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1393
- chore: rivus-bench を v0.43.0 に上げる(depth・combo・lookup の新しい軸) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1391
- test: elemHeld の別経路を入れ物の入れ子で確かめる(検出は変わらない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1394
- feat: Rust の BTreeMap::append にモデルを足す(G19 T1: 直さない理由の確認つき) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1395
- refactor: 別名の要約の上限を一か所にそろえ、戻り値の場所の集め方を一つにする(検出は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1396
- fix: derive(Debug) が呼ぶフィールドの fmt の辺を derive の位置に置く(Rust、検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1398
- chore: レビューの follow-up の小さな直しをまとめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1401
- refactor: 定数の比較の判断を constcmp.Fold に寄せる(Dart の刈り込みで検出が動きうる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1404
- test: BTreeMap::append を zoo の cell と arg1[]→arg0[] の固定ケースで確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1406
- refactor: constcmp.Fold の言語を型で受け、テストの名前をそろえる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1407
- ci: 5 分を超えるジョブの組を分け直す(bench の go・rust、test の PIN3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1408
- fix: Rust の derive の呼びの移動を std の derive に絞る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1410
- docs: shard.sh の PIN3 の説明を今の並びに合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1414
- docs: reorder の混ぜを removeAt(k) でも絞らない理由を残す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1411
- chore: レビューの follow-up の小さな直しをまとめる(keyindex: キーのフィールドへの後からの書き込みでセルを諦める) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1416
- test: proc-macro の derive が書いた Rust の呼びを derive の位置へ動かさないことを固定する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1418
- test: Rust の lock_shape の固定ケースと rust_flow_test の数を足す(#1412 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1419
- docs: taint のコメントの follow-up と dropKeyWrites・alias セルの固定ケース by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1423
- fix: Rust の入れ子の get_mut の流れを見つける(depth--elel-4 の silent_miss、検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1421
- fix: ratchet の失敗に gone の entry での承認を案内し、rust_flow_test に try_read を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1425
- fix: Go の鍵の索引: 要素のアドレスを渡す呼び出し越しの鍵の書き込みを拾う(検出が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1427
- test: Rust の iter_mut の別名に、別の map へ漏れない decoy と enumerate の case を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1428
- perf: Go の鍵の索引の calleesMayWrite をメモ化し、拾えない形の見逃しを固定ケースに残す(#1427 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1430
- docs: Rust の dispatch の対照 6 行と calls の extra 4 を直さない理由を書く(コメントのみ) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1431
- ci: PR の CI で combos を main だけにし、shell テストを絞る(G26 第 5 弾・案 B) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1432
- feat: Pages の codegen と programs の call の表に implicit: uncertain の列を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1433
- ci: bench-codegen の step 名を、Pages も読む今の事実に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1434
- test: programs の call の表の implicit: uncertain の値と正解の行の和を確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1435
- ci: bench-langs.sh で combos を PR で走らせる条件に、測りが読むファイルを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1436
- docs: 理由の無かった Rust の残り 2 件に、直さない理由をコードのコメントで書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1437

## [v0.1.10](https://github.com/yagihash/rivus/compare/v0.1.9...v0.1.10) - 2026-12-14

### Features
- feat: Dart の Function.apply に model を足し、fn-apply の calls を edge にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1135
- feat: PR の CI の run の成果物から基準のファイルを書き換える scripts/bench/from-ci.sh by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1138
- feat: rivus-bench v0.36.0 の精度の軸(axes)を取り込み、軸ごとに測る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1150
- feat: 抽出器が落とす所(asm・union の欄の読み・async の本体)で注を出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1159
- feat: Arc::clone と Rc::clone を同じ場所を指す別名にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1160
- feat: Rust の std::sync::mpsc のモデル(shared_fields) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1171
- feat: Stream.fromIterable の 1 要素リストを await for だけで読むとき順序の注を落とす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1180
- feat: sync: true の listen の辺を add の場所へ移す(graph calls の出力が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1186
- feat: Pages の推移を数が動いた点だけ描き、rivus-bench の変わり目に区切りを入れる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1207
- feat: Pages の推移のグラフを横いっぱいに伸ばし、目盛りと最新の値を出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1212
- feat: Pages の見出しの大きさを 1 つの比にそろえ、数の列を tabular-nums で右にそろえる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1213
- feat: Dart の StreamSubscription.onData に calls の行を足す(onData を使うコードの finding が増えうる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1208
- feat: Pages に見出しへの目次を付ける(広い画面は左の余白、狭い画面は上の帯) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1215
- feat: Rust の thread::scope・Scope::spawn・ScopedJoinHandle::join のモデルを足す(G23 Rust 手順 5、既定の動きが変わる: scope の finding の分類) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1237
- feat: numeric_stop の注を止まった呼び行に付ける(既定の silent_miss 7→uncertain_miss、patch) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1248
- feat: graph に、calls: の行が走らせる閉包への辺をライブラリの呼びから作る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1247
- feat: モデルの to に result[]・result[k] を書けるようにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1259
- feat: maps.Clone をセルを写すモデルで書く(clone_key・clone_val) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1260
- feat: Rust の欄・リストに入れた関数値(Box<dyn FnMut>)の呼びを、入れた閉包の呼びとして追う by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1279
- feat: Vec のペアを iter_mut で回して取り出した Box<dyn FnMut> の呼びを、入れた閉包の呼びとして追う(PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1287
- feat: rivus analyze -batch で複数ディレクトリを 1 プロセスで解析する (PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1306
- feat: benchcmp の Go の flow を rivus analyze -batch で回す (PR 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1307
- feat: collapse_debuginfo のマクロが書いた呼びを呼び出しの位置に置く(Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1312
- feat: drop glue が呼ぶ中身の型の drop への辺を Rust の graph に出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1313
- feat: vec! の clone への辺を Rust の graph に出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1314
- feat: Rust の ? と閉包の呼びに unknown を出し、残りの理由を書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1339
- feat: Rust の get_mut の定数キーの書きをキーのセルに入れ、values_mut・iter_mut の書きは注なしで届ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1340
- feat: push の前に bench のラチェットの失敗を見つける precheck.sh を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1342
### Bug Fixes
- fix: join の absorbWhole が /cap: の段を param 全体に吸収して見逃すのを直す(#1128 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1142
- chore: 旧 1 ファイルの base の分岐を取り除き、base の基準の取り出しの失敗を失敗にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1144
- fix: Rust のメソッド内の同名の型の暗黙の drop が別の impl を呼ぶのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1151
- fix: from-ci.sh を今の CI の成果物の名前に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1154
- fix: Dart の関数値の cell の fallback で欄の path を保つ(既定の finding が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1156
- fix: Rust の Index::index が要素のフィールドを平らにして誤報告する(findings が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1152
- fix: Dart でリストに詰めた・回した閉包の呼びを辿る(finding が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1153
- fix: Dart と taint の小さな follow-up(unmodeled の数え方、固定ケース、コメントほか) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1167
- fix: Rust で、アドレスが copy を通るフィールドの上書きが kill として効くようにする(G19 nest の false_positive) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1168
- fix: Dart でコンテナに入れたオブジェクトのフィールドの経路が深さの上限で落ちる見逃しを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1163
- chore: capcell のコメントとテストの組み、test_test.sh の重複、axes.jq の説明を直す(#1162、#1167 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1170
- fix: Dart の同じ関数でスプレッドしたリストの閉包が捕まえた値を落とす見逃しを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1174
- feat: Dart の topic の条件を定数の集合で決める(PR 2/2、既定の結果が変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1173
- fix: Dart でフィールドの StreamController を listen するコールバックに値が届かない見逃しを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1177
- fix: Rust の async ブロック・async fn を引数で渡して poll すると流れが切れる見逃しを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1183
- fix: Dart topic の固定ケースを言語に合わせ condVerdict をキャッシュする (1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1191
- fix: SDK の型を実装するメソッドを parameterSet の external に入れる (2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1192
- fix: Dart の sync listen の follow-up(subs の冪等化・onData・固定ケース) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1193
- fix: Dart の sync listen のフィールドの鍵をクラスの族で作る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1197
- fix: Rust の by-ref で捕まえた変数への poll 後の代入が先の poll に漏れないようにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1188
- fix: Rust の union の別の欄の読みと inline asm の入力を運び、silent_miss を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1203
- fix: Go で返した関数値がキャプチャしたポインタに書いたものを元の変数に結ぶ(見つかる経路が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1195
- fix: Go でフィールド・要素に入れて渡した関数値が書いたものを元の変数に結ぶ(見つかる経路が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1202
- fix: Arc の別名へ関数・閉包・thread の中から書いた値を元の Arc から読めるようにする(見つかる経路が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1205
- fix: Dart の deepNarrowC の誤検出を直す(#1099 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1210
- fix: Dart の spread で keys・values を上書きした MapBase 派生の流れの見逃しを直す(#1018 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1214
- fix: 標準ライブラリのメソッドに渡したフィールドの住所も上書きの kill を効かせる(PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1179
- fix: 関数値つき解析の保存の鍵に深さを入れ、並列で結果が揺れないようにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1218
- fix: Rust の &mut self メソッドによるフィールド上書きを strong update にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1220
- fix: Pages の推移の最新の「数え方変更」ラベルを直前の点のラベルと重ねず、sanitised の説明を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1228
- fix(rust): ref mut の payload への上書きを strong update にする(誤検出が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1227
- fix: Dart の dynamic 呼びを同名メソッドの候補で解く(dynamic-call の見逃しが減り、同名の誤報告が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1219
- fix: move で入る数・文字列・真偽は thread の並行の注を外す(既定の動きが変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1233
- fix: Dart の dynamic 呼びの候補を dynamic に入る前の型で絞る(同名の誤候補と対照の誤報告が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1240
- fix: 自前の impl の clone/deref にはモデルを重ねない(既定の動きが変わる: 誤検出が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1238
- fix: Rust の定数の添字の配列の要素を区別する(誤検出が減る・PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1244
- fix: Dart の dynamic 呼びの候補の穴を直す(SDK の受け手の model・名前つき引数・private 名・extension type) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1254
- fix: 標準ライブラリの閉包も捕えた値を運ぶ(maps.Keys→slices.Sorted の見逃し) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1253
- fix: Rust のフィールド・配列・for の項目に入れた関数の呼び先を求める by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1255
- feat: Go の strong update を呼びに通し、Go の axes overwrite--ref の誤検出 2 行を消す(既定の finding が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1266
- feat: 定数で決まる分岐を刈り、Go の axes branch の誤検出 4 行を消す(既定の finding が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1267
- fix: Rust の pkg の文脈の見逃しを直す(project の下の path 依存の crate を project の code として扱う) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1246
- feat: 定数分岐の刈りに Dart を足し、axes branch の誤検出 4 行を消す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1271
- feat: Dart のコンストラクタで作ったオブジェクトをセルにし、overwrite--call の誤検出 2 行を消す(試作) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1268
- fix: 返した値の別の欄へ汚染が届く誤検出を直す(要約の ret で欄の形を保つ、findings が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1265
- test: Dart の固定ケースとコメントの follow-up、dynamic 呼びの await を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1274
- fix: 関数が返す map のキーと値を混ぜない(Go の誤検出が減る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1272
- ci: bench の言語の判定を bench-langs.sh の 1 か所にし、bench 無しの ci-ok を確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1278
- fix: 共有閉包の sink 誤帰属を直し、要素ポインタ書き込みの見逃しに注を付ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1286
- fix: Rust の自前 Deref の誤検出を消す(平らな渡しを止める) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1275
- feat: Rust の Vec::append・Extend::extend のモデルを足す(見逃し 3 行、報告される流れが増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1291
- fix: Rust の HashMap・BTreeMap のモデルでキーと値をセルに分ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1298
- fix: BTreeMap の first_key_value・pop_last などをセルから読むモデルにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1303
- feat: 比較演算子・assert_eq!・dbg! が呼ぶ derive の関数への辺を Rust の graph に出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1305
- fix: copiedOnly が dynamic_dispatch・pointer_alias の注を plain と見るのをやめ、TestGCPRows の時間を戻す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1309
- test: taint の follow-up(表のテスト・固定ケース・constKeySeg の C1/双方向制御文字の escape) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1318
- fix: Rust の HashMap で定数キーごとにセルを分け、誤検出と caveat を減らす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1316
- perf: KeepShape の展開を覚えて TestGCPRows を速くし、時間の予算を持たせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1325
- fix: batch の job ごとのメモリ上限を戻し、後ろのデータを拒む by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1329
- fix: Rust の bool 引数の分岐を呼び出しの定数で決める(axes branch--call) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1338
- fix: コンテナに入った &mut 越しの書き込みの見逃しに pointer_alias の注を付ける(Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1345
- fix: Rust の map を (k, v) の列から作る呼びの見逃しを直す(Rust の flow が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1343
### Dependencies
- chore: Go を 1.27.5 に上げる(版の要件が 1.27.4 から 1.27.5 になる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1137
- chore: rivus-bench を v0.38.0 に上げる(std の 15 行が implicit に) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1245
- chore: rivus-bench を v0.39.0 に上げる(Go の docsearch、holdout) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1308
- chore: rivus-bench を v0.41.0 に上げる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1347
### Other changes
- ci: bench-flow-default を rows と combos の part に分けて CI の壁の時間を縮める by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1139
- fix: Dart の Function.apply の名前付き引数を 3 つ目以降の parameter にも届ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1140
- refactor: 基準のファイルを言語・ものさし・向きごとに分ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1141
- fix: Rust の target を graph の key に入れ、toolchain の直書きとコメントを直す(#1129・#1133 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1143
- test: rust_verify をシェルテストで守り、cargo clean の失敗をログに出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1145
- fix: base の基準の取り出しの失敗を calls でも失敗にし、benchcmp と CI のシェルを整える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1146
- feat: rivus-bench を v0.35.0 に上げ、Dart と Rust の入れ子の文脈(nest)を取り込む by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1148
- test: dev-setup.sh の Go・Dart の版と checksum がそろっていることをシェルテストで確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1147
- test: Dart の mark が name に書き tag を読む形の偽陽性を既知の固定ケースにし、原因を調べる(#1128 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1149
- feat: rivus-bench を v0.37.0 に上げる(取り込み、直さない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1155
- test: 構造体・レコードを恒等関数に通す形の誤検出を固定する(測りの手順 1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1157
- fix: Rust と cmd の小さな follow-up(type_head の panic、elemViews の固定、skipParams、graph key のテスト) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1161
- fix: CI とシェルの follow-up をまとめて直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1162
- test: thread::spawn の control を足す(G23 Rust 手順 2、model は変えない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1164
- chore: Rust の小さな follow-up(#1159 #1160 #1168) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1169
- test: copy を通ったアドレスが呼び出しと閉包に渡る形の対照(#1168 follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1175
- test: Dart の topic で配る bus の固定ケース(PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1172
- chore: cellorder.go のコメントの折り返しと capcell テストのメッセージを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1176
- docs: G23 eventbus・plugins の Next 越しの受け手と Dart の other-field の原因を調べ、直さない理由を書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1178
- fix: 閉包の根が空のリストでも捕まえた値を写し、写す一歩の注をそろえる(#1174 follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1182
- docs: #1178 のコメントを #1173 の後の事実に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1181
- test: Dart の seqorder・fieldlisten と Rust の channel の端の follow-up by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1184
- feat: Dart listen 手順 2: broadcast・複数 listener・pause の固定ケース(graph calls の出力が一部変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1187
- docs: OpAlloc の shared_fields の枝の費用を測った数をコメントに残す(#1171) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1185
- docs: poll のコメントと benchcmp の topic の記述を今の動きに合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1189
- feat: Dart listen 手順 3 — フィールドのコントローラーの add と listen を鍵で結ぶ(graph calls の辺が add に移る) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1190
- refactor: Dart の fieldconsts の推移閉包を 1 か所に、condVerdict の鍵の割り当てを減らす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1194
- test: Dart の固定ケースの follow-up(fieldlisten の Completer を別メソッドに分けた形) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1196
- test: Dart の sync listen と fieldconsts のフォローアップ(補助の整理、onData の固定ケース、キャッシュの引数テスト) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1198
- test: Dart の sync listen の onDataNewC のコメントを直し、同名のフィールドが鍵を共有する形を固定する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1199
- test: Dart の sync listen のテストで、呼び出しが graph に無いときに edgesAt の 0 が通るのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1200
- test: putHeldCaps の container の注の判定を d と dl で固定ケースにそろえる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1201
- ci: ラベルで分類できない変更を Other changes に載せる by @yagihash in https://github.com/yagihash/rivus/pull/1206
- fix: Rust の coroutine と union の小さな follow-up(#1188、#1203 のレビュー) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1204
- feat: Pages 規模の見張りの比の列を 1 つに詰め、行の高さをスパークライン 1 本分にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1209
- feat: thread::spawn の閉包の戻り値を JoinHandle へ運び、arg0→result を外す(thread:ret の false_positive を消す) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1211
- docs: Pages の日本語から無理な訳語をやめる(技術用語は訳さない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1216
- docs: Go の関数値と別名のコメントを直し、boundrecv に近似の境目と値 receiver の固定ケースを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1221
- fix: Pages の follow-up(使われない CSS の削除、推移のラベル、伸ばす SVG のテスト) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1222
- test: zoo-dart の to_later に listen の閉包の vuln5 を戻す(#1208 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1223
- test: 呼び先の分からない閉包を thread::spawn に渡す固定ケースを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1224
- test: Dart の spread で下位クラスだけが values を上書きする固定ケース(見逃しにならないことの確認) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1225
- test: 深さの違う呼び方の Dart の固定ケースを足し、funcspec・capalias のコメントを実装に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1226
- refactor: alias 呼び出しの判定を 1 つにし、noteCut と切れ目のテストを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1229
- test: Dart の固定ケースのテストの本体を helper に寄せ、basemapspread の使わない関数を消す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1230
- Pages: 推移を階段状に描き、目次の帯の高さを文字の大きさに揃える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1231
- test: Rust の spawn_unknown の印を @source/@sink に直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1232
- fix: Rust の union の中の struct の欄の見逃しに注を付け、storeNoted と cellorder のコメントを実装に合わせる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1234
- docs: taint のコメントを実装に合わせる(#1229、#1234 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1235
- test(rust): 2 variant の enum で ref mut の上書きが他の腕の流れを消さないことを固定する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1236
- test: Dart の eventbus の購読者の固定ケースと、落ちた対照 13 行の原因の調査 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1239
- docs: std の構造的な誤検出と value_dependent の行を直さない理由をモデルのコメントに書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1241
- fix: Pages の推移のテストを強め、数え方変更ラベルが .tg の上にはみ出さないようにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1243
- fix: numberStopped の出口の数え方の確認と、注の固定ケース・コメントの直し by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1251
- fix: Dart の followedBy にモデルを足し、expand・fold・reduce の recv→result を外す(G21) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1249
- test: Pages の重なりの確かめの高さと dart_bus_subs のケースの読み方を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1252
- test: std の iter.Seq(maps.Keys→slices.Sorted)の無言の見逃しの再現と原因 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1250
- docs: LowerHex@prefixlen の緩めの reason を、直さない理由に直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1256
- perf: bench の rivus の子に GOMAXPROCS を分けて CPU の取り合いをなくす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1257
- ci: PR では変わった言語の bench だけを回す(main と手動の実行では全部回す) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1258
- docs: eventloop の control_ok の loosen の理由を、切り詰めから来る経路に直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1263
- docs: eventbus の control_ok の緩めの reason に直さない理由を書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1262
- test: eventbus (Rust) の対照が落ちる形を rust-flow に固定し、原因を調べる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1264
- test: match の scrutinee の Drop を関数が返した値から呼ぶ形の見逃しを testdata/rust-flow に固定する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1270
- fix: 依存の閉包の cell を戻し、標準ライブラリの閉包だけに限る(main の test (2) が止まる件) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1269
- test: レビュー follow-up(overwrite の負例、evalConst の一本化、model の拒否のテスト) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1273
- test: Rust の固定ケースと valuecalls のテスト、コメントの follow-up by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1276
- chore: loosen.json の使われていない項目を外し、reason の書き方を決める by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1277
- fix: Go の errors.Unwrap の Unwrap メソッドが分かる呼び出しで unmodeled の運びを出さず、errors-unwrap の match の緩めを戻す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1280
- feat: Rust の閉包が捕まえた関数値の呼びを追う(next: Handler など) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1282
- fix: Go・Dart の map の値を定数のキーごとのセルに分け、maps.Clone@other の緩めを外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1281
- fix: 本体のない Unwrap でも errors.Unwrap の値を落とさない(#1280 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1283
- test: Dart の捕捉変数で定数分岐が刈られない固定ケースと、言語ごとの演算子のコメントを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1284
- test: PlainSub の取りこぼしの固定、return が末尾である前提のコメント、model_test の絞り by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1285
- test: registry の答えのキーを与えて skip から外し、Dart objoverwrite の N の説明を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1288
- fix: slice の要素を append で書く関数でも、要素の record の欄を呼び出しの境目で保つ (G25 A 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1289
- fix: slice へ要素を書き戻す関数でも、要素の record の欄を保つ (G25 A 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1290
- test: Vec::extend・HashMap::extend の固定ケースを rust-curated に足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1293
- test: Rust の関数値のリストの固定ケースと boxedelems.go のコメントの follow-up by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1294
- refactor: taint の follow-up(本体の有無の判定の一本化、constKeySeg の制御文字、mapthru の固定ケース) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1295
- fix: モデルがセルへ書いた値が、ポインタ越しの変数の move・代入の後に届かない見逃しを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1296
- test: Rust の固定ケースの follow-up(std のモデルの README、Mixed のコメント、関数値のリストの 2 形) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1297
- test: rust-curated の fnlist.rs に別のリストへ push して呼ばない対照を足す(#1297 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1299
- docs: rust-curated の README の集計から、古い数と無い文書への参照を外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1300
- docs: rust-curated の冒頭コメントから ADR への参照を外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1301
- test: rust-curated に、同じ maker・同じ helper を 2 か所から使うと呼び先が区別されない限界の固定ケースを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1302
- chore: rust-curated の lib.rs で mod 宣言をアルファベット順に戻す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1304
- fix: Rust の残りの見逃し(nested field・calls の行・numeric_stop の数え方)を原因ごとに直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1292
- ci: テストだけ・bench が読まない testdata だけの変更では PR の bench を回さない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1310
- feat: benchcmp の Go の combos・programs・std・axes を rivus analyze -batch で回す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1311
- test: mapkv のドット入りパス・recvBoxed・Dart のグローバルのリストの別名の見逃しを固定ケースに by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1319
- ci: bench の短いジョブをまとめてジョブの本数を減らす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1317
- ci: script-tests.sh の 21 本のテストを並列に回す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1321
- ci: bench 系の全ジョブに Go のビルドキャッシュを入れる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1322
- feat: モデルでタプルの欄を書き分け、BTreeMap::first_key_value などのキーと値を読み分ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1323
- ci: bench-flow-default を PR では走らせず、main への push と手動の実行だけにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1326
- ci: 1 言語だけに効くパッケージの変更では、その言語の bench だけを回す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1327
- perf: benchcmp の Rust の Cargo.lock を同じ manifest なら 1 回の cargo で作って写す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1324
- revert: copiedOnly の onlyContainerNotes の緩めを戻し、main の TestGCPRows を時間内に戻す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1328
- perf: KeepShape の出力では使わない expandElem を呼ばない(#1325 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1331
- refactor: benchcmp の prefetch の定義を Lang.Batch にまとめ、batch の比較テストを足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1330
- chore: rivus-bench を v0.40.0 に上げる(Dart・Rust の docsearch holdout) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1332
- docs: CI の古いジョブ名を bench-small などに直す(#1317 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1334
- test: bench の言語別パッケージが全言語のパッケージから import されていないことを確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1336
- feat: Rust の alias 越しの書きが定数キーの読みに届くとき container_element_imprecision の注を付ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1333
- fix: pipefail の下の | head による SIGPIPE で bench-small が落ちるのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1337
- test: 別 crate の属性のない macro_rules の呼び位置を固定し、コメントをそろえる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1341
- refactor: 当たりが 0 だった benchcmp の Cargo.lock キャッシュを外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1335
- ci: script-tests の各テストの所要時間を出し、split-check_test を短くする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1344
- chore: CI と benchcmp のレビューの follow-up を直す(ジョブ名・local・logUnusedPrefetch・truth の欄・batch の RSS) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1346
- ci: 既定のフラグの測りを回す例外から benchcmp の doc.go とテストを外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1348
- feat: コンテナに入った &mut を通る書き込みを、参照先への書き込みとして追う(Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1349
- perf: ヒープが小さい間は GC を弱めて小さな解析を速くする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1350
- perf: Rust の抽出器を opt-level 1 でビルドして CI の待ちを減らす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1351
- perf: TestGCPRows の解析をプロファイルし、elemTrunc の確保を減らす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1352

## [v0.1.9](https://github.com/yagihash/rivus/compare/v0.1.8...v0.1.9) - 2026-12-11

### Features
- feat: rivus-bench を v0.21.0 に上げ、Rust の並行の組み合わせをラチェットと Pages に入れる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1081
- feat: rivus-bench を v0.24.0 に上げ、合成プログラム eventbus と plugins を programs の測定に入れる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1082
- feat: implicit_callee_unknown の行に analyze が見つけた呼び先を found で足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1093
- feat: 規模の見張りに、揺れの無い数と抽出器の時間を記録だけで足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1113
- feat: rivus-bench を v0.32.0 に上げ、動的な呼び(dyn)と listen-async を取り込む by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1118
- feat: Rust の抽出器の target を RIVUS_RUST_TARGET で選べるようにし、linux 固定を README・skill に書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1129
- feat: rivus-bench を v0.33.0 に上げ、Go の入れ子の文脈(nest)を測定に入れる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1131
### Bug Fixes
- fix: Rust の標準ライブラリの見逃し 4 行と誤検出 2 行を直す(len の数、replace、join) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1078
- fix: go 文の concurrency の注を、コピーの引数で外す(既定の挙動が変わる。finding の数は変わらない) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1079
- fix: Dart の Map の値を通した書き込みの見逃しを直す(findings が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1088
- fix: capcut の名前で狭める処理の見逃し 2 点を直す(#1053 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1092
- fix: Go のフィールド・要素・interface に入れたポインタ越しの書き込みを読む(見つかる経路が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1090
- fix: 経路の深さの上限で * と [] を段として数えない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1097
- fix: Dart の List の要素のフィールドへの書き込みの見逃しを直す(findings が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1101
- fix: strconv.ParseBool の文と applyModel の NumericFlows の順序(#1065 の follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1102
- fix: 解析と Dart のモデルのレビューの follow-up をまとめて直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1103
- fix: flows_unless_body の行に numeric_flows と calls を書けないようにし、zoo_pkg_test のコメントを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1106
- fix: コンストラクタが始めた読みが後で埋まるセルの sink を、注と結果起点の要約で拾う by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1109
- fix: 規模の見張りの read_ms を decode だけにし、Dart 抽出器の片付け by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1117
- fix: 自分だけで持つ物の読みに concurrency の注を出さない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1123
- feat: Rust の抽出器の target を x86_64-unknown-linux-gnu に固定する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1125
- fix: widen が閉包の捕まえた値の段をまとめて失い、閉包のリストの .tag を見逃すのを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1128
- fix: CI の Rust extractor は、キャッシュに保存する前に source の hash がキーと合うかを確かめる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1134
### Dependencies
- feat: rivus-bench を v0.30.0 に上げる(手順 1: 版の引き上げ) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1112

## [v0.1.8](https://github.com/yagihash/rivus/compare/v0.1.7...v0.1.8) - 2026-12-10

### Features
- feat: benchcmp combos で Dart の async の組み合わせを測る(PR 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1068
- feat: Dart の async の組み合わせをラチェットと Pages に入れる(PR 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1069
- feat: 組み合わせ(combos)の control_ok をラチェットで守る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1072
- feat: benchcmp の uncertain_miss の行に、拾った uncertainty の kind と場所を出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1071
- feat: 解析し直しで追う関数値の呼びに、graph で呼び先を全部は出していない印を付ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1075
### Bug Fixes
- fix: Dart の Map.values / Map.entries の for-in で要素への書き込みを見逃さない(finding が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1073
- fix: 標準ライブラリのモデルの過大近似(%T・Join の区切り・Dart の length など)を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1076
- fix: Dart の Future.then の結果に受け手の値が混ざらなくなる(既定の動きが変わる) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1077
### Dependencies
- chore: rivus-bench を v0.19.0 に上げる(PR 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1067

## [v0.1.7](https://github.com/yagihash/rivus/compare/v0.1.6...v0.1.7) - 2026-12-09

### Bug Fixes
- fix: Dart の層を重ねた合成プログラムの見逃しを 0 にする(別名の近似。流れない所にも注意つきの finding が出ることがある、既定で findings が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1047
- fix: Dart の elemPointees・retAliasLocs 経由の流れに pointer_alias を付ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1050
- fix: Dart の list の要素が持つ別のオブジェクトへの書き込みの見逃しを直す(finding が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1059
- fix: benchcmp の uncertain_miss を、経路の上の uncertainty だけに絞る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1060

## [v0.1.6](https://github.com/yagihash/rivus/compare/v0.1.5...v0.1.6) - 2026-12-09

### Features
- feat: benchcmp programs で層を重ねたプログラムを数える (PR 2/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1033
- feat: プログラムの数をラチェットで守る CI のジョブを足す (PR 3/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1034
- feat: プログラムの数を Pages に出す (PR 4/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1035
- feat: Dart の関数値を引数・フィールド経由で呼ぶ形を解析し直して追う(既定で findings が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1043
### Bug Fixes
- fix: Dart の Map.putIfAbsent / update がキーと値を map のセルに書く(PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1017
- fix: Dart の map の spread でキーと値を分けて写す(PR 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1018
- fix: ValuePartial の関数値の呼びを generator の委譲先にしない (1/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1030
- fix: 本体のある依存を型だけで検査とみなさない (2/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1028
- fix: nodelete の読みを削除のある map の読みに絞る (3/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1029
- fix: 関数値の候補の数を総称の本体を外したあとで数える (6/6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1031
- fix: Rust の比較メソッドの動的呼び出しの候補を、受け手の型の実装だけに絞る(PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1036
- fix: Rust の比較の式で値の流れが切れる見逃しを直す(PR 2/2、-numeric-taint で検出が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1038
- fix: Dart のパターンが読んだ値に型をつける(既定で findings が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1039
- fix: Rust のマクロが呼ぶ Display/Debug の impl を流れに書く(既定で findings が増える) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1042
### Dependencies
- feat: rivus-bench を v0.14.0 に上げる (PR 1/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1032

## [v0.1.5](https://github.com/yagihash/rivus/compare/v0.1.4...v0.1.5) - 2026-12-08

### Features
- feat: Dart のリストのリテラルの if・?x・for の要素の位置にセルを付ける(G18 K1・K2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/984
- feat: Go の recover() に、defer した関数の panic の値を結ぶ(G18 C) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/985
- feat: Dart の暗黙のコール参照を call の tear-off として書く(G18 O) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/986
- feat: rivus-bench v0.9.0、Go の文字列の組み合わせを既定のフラグでラチェットに by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/987
- feat: Dart の spread・rest パターン・Set の要素にも位置のセルを付ける(G18 K3・K4・M) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/993
- feat: Go の map の定数のキーの delete を強い書き込みにする(G18 E2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/996
- fix: Rust の抽出器の Drop の呼び先を、HashSet の順に依らず決める(PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/999
- feat: rivus-bench v0.12.0(Dart の :ret、Rust の文字列の組み合わせ)を数えてラチェットに入れる(PR 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1000
- feat: Dart の map の定数の整数のキーごとにセルを付ける(G18 E1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1005
- feat: Dart の yield* を順の注で数え、要素が 1 つのジェネレータの注を外す(G18 F2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1006
- feat: Go の既定で -char-taint を on にする(finding が増えうる)(G18) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1011
### Bug Fixes
- fix: 呼び先で文字を読んで呼び出しに渡す形の numeric_stop の注を呼び元に届ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/988
- fix: 規模の見張りを CI で言語ごとに測り、Pages は読むだけにする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/992
- fix: 構造体の要素のフィールドと m[k]++ の要素の注を外す(G18 PR 1/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1013
- fix: ジェネリックな関数の関数リテラルを候補 1 つにまとめる(G18 PR 2/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1014
- fix: append の追加位置と s[k:] の添字を保つ(G18 PR 3/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1015
- fix: Dart の catch が箱の外の記号の要素を延ばさないようにする(G18 PR 4/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/1016
### Dependencies
- feat: rivus-bench を v0.8.0 に上げ、Rust の組み合わせを文脈ごとに数える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/980

## [v0.1.4](https://github.com/yagihash/rivus/compare/v0.1.3...v0.1.4) - 2026-12-08

### Features
- feat: rivus-bench を v0.6.0 に上げ、組み合わせの行を文脈ごとに数える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/957
- feat: 組み合わせの行(combo-flow・combo-calls)にラチェットを付ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/962
- feat: Pages に組み合わせの行の文脈ごとの表を出す(G16) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/963
- feat: IR を rivus.ir/3 に上げ、関数値の候補を宣言の関数型で絞れるようにする(G17 PR 1/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/965
- feat: Dart の extractor が関数値の型を書き、型の合わない候補を外す(G17 PR 2/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/966
- feat: Dart の getter・演算子・カスケードも受け手の静的な型で候補を作る(G17 PR 3/4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/967
- fix: Go の map の定数のキーの値にセルを分け、注を外す(G18 1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/970
### Bug Fixes
- fix: Dart のメソッドの呼び出しの候補を、受け手の静的な型から作る(G17 案 1(a)) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/949
- fix: 値の流れのラチェットで match_caveat が基準と違えば落とす by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/950
- fix: Go の配列の要素と yield の余計な呼び先の候補を減らす(G17) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/954
- fix: bench の flow.sh の Dart の extractor と、約束で合わせた呼び先の ran を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/958
- fix: Dart の sync* の関数の辺を、呼んだ位置から反復の位置に移す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/964
- fix: Go の配列の要素の関数値の候補を、ループの中の alloc で止めて絞る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/972
- fix: Dart の Object・dynamic の == から上書きした == への辺と、受け手の型での絞り込みの残り by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/974
- fix: 渡した先の要約が欠けうる閉包の assumed_call を残し、pathTrunc と dogfood の記録を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/975
- fix: Go の局所のスライス・チャネルから読む関数値の候補を絞る(G17、組み合わせの extra 918 → 0) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/976
- fix: 受け手の型が関数の中で 1 つに決まる interface の呼び出しに dynamic_dispatch を付けない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/977
### Dependencies
- feat: rivus-bench を v0.7.0 に上げ、Dart の組み合わせを文脈ごとに数える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/960

## [v0.1.3](https://github.com/yagihash/rivus/compare/v0.1.2...v0.1.3) - 2026-12-07

### Features
- feat: Dart の定数のインデックスの要素を分けて追う (PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/939
### Bug Fixes
- fix: pages-build.sh が大きな JSON を引数で渡さずファイル経由にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/934
- fix: 型で決まった候補の閉包にも、同じ関数で作った束縛を付ける(G18 1/2 PR 1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/946

## [v0.1.2](https://github.com/yagihash/rivus/compare/v0.1.1...v0.1.2) - 2026-12-07

この版の変更は #892 で CHANGELOG に入ったが、そのマージのコミットを tagpr がリリース PR のマージと見分けられず、タグが打たれなかった。#923 で打ち直した。

### Features
- feat: 呼び出しのグラフに std が呼ぶメソッドの辺と印を出す(fmt・errors) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/894
- feat: sort・slices・strings のコールバックと std のイテレータに暗黙の辺を出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/895
- feat: Dart の暗黙の呼び出しに辺か uncertainty を出す(G12) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/896
- feat: Go の std のコールバックの表を go-callbacks.yaml の calls の行にまとめ、graph をそこから作る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/912
- feat: analyze が std の暗黙の呼び先(fmt・errors・sort.Sort)を適用する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/913
### Bug Fixes
- feat: 候補が 0 の interface 呼び出しの呼ぶ位置に uncertainty を出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/897
- fix: implicit の辺を通る path は uncertain にし、暗黙の辺の follow-up を直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/901

## [v0.1.1](https://github.com/yagihash/rivus/compare/v0.1.0...v0.1.1) - 2026-12-06

### Bug Fixes
- fix: Dart の mixin の super は未解決の適用があれば辺を確定させない(PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/884
- fix: Dart の到達しない位置を出さない、closed-world の e2e を足す(PR 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/886

## [v0.1.0](https://github.com/yagihash/rivus/compare/v0.0.23...v0.1.0) - 2026-12-06

### Features
- feat: benchcmp の集計に LineOnly と呼び先の近似を別の欄で出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/766
- feat: 規模の見張りを main の push で回し、Pages に推移を出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/792
- feat: bench の基準の検査を、定義・正解の変更のときだけ警告にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/800
- feat: 要素の上書き・ループの defer・チャネルの順を uncertainty として全体に出す(G4 D・E・F) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/810
- feat: 呼び出しの正解の行を rivus の辺と突き合わせて分類するコア (G6 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/827
- feat: benchcmp calls と make bench-calls で呼び出しの分類を出す (G6 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/830
- feat: Dart の閉じた世界の前提を使ったことを summary の注と uncertainty で言う by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/832
- feat: analyze -graph で bench-flow の抽出を 1 回にする by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/852
- feat: Dart の yield・for の順の注を、1 要素のコレクションなら外す (PR 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/872
- feat: rivus skill check で skill と rivus の版の組み合わせを答える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/879
- feat: skill rivus-usage の SKILL.md と、例を実際に動かすテスト(PR 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/880
- feat: skill rivus-usage の references 6 つと README の 1 行(PR 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/881
### Bug Fixes
- bump-tap の ghmint の policy を bump-tap にする by @yagihash in https://github.com/yagihash/rivus/pull/702
- fix: auto-merge の ghmint トークンに workflows:write を足す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/758
- fix: benchcmp で暗黙の流れとハーネス呼び出しの uncertainty を 7 分類から外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/776
- fix: -numeric-taint で len / cap が taint を運ぶ(fmt の 4 行の見逃し) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/780
- fix: Dart の file: URI import を読まないことを位置つきで言い unread に数える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/784
- feat: 定数のインデックスで配列・スライスの要素を分けて追う(誤検出 C) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/793
- fix: 関数の中のセルの読みが、後ろの書き込みを見ないようにする(G4 B) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/795
- fix: 関数の中のセルへの書き込みを強い更新にする(G4 A) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/798
- fix: Dart の file URI import 判定・stderr と lenshape の cap・num.toInt のテスト by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/802
- fix: 閉包が捕まえた変数の誤検出を強い更新で直す(funclit--closure) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/803
- fix: giant の時間が超線形に伸びる原因の blockGuards を直し、調べた結果を README に書く by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/806
- fix: benchcmp で finding 自身の uncertainty を数える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/801
- fix: 要素を分けて追えている経路の container_element_imprecision の注を外す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/813
- fix: scripts/ci と Pages の小さな直し(コメント、stderr、cssstr、-only、フラグ名) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/811
- fix: 順の注の探索に上限を入れ、チャネルの注を絞る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/814
- fix: Dart の候補が 1 つのインスタンスメンバ呼び出しを static で出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/818
- fix: Dart の拡張型の主コンストラクタを出力し、呼び出しを本体なしにしない by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/821
- fix: Dart の primary constructor を関数として出力する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/822
- fix: Dart のフィールドの暗黙のゲッターをメソッドの実装の候補に入れる by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/823
- fix: Dart の候補の取りこぼしを直す(複数パッケージ・body-replaced・無い part) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/829
- fix: Dart の enum の primary constructor を関数として出力する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/835
- fix: Dart でフィールドを override するゲッター・セッターを呼び出しとして出す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/837
- fix: Dart の assert のメッセージと null-check パターンの見逃しを直す by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/848
- fix: select で nil のチャネルの case の本体を選ばれないものとして扱う by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/849
- fix: 同じ関数で閉じる順の注を、順番が結果に効かない形から外す(手順 1 の PR 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/850
- fix: Dart の extractor の review follow-up(noSuchMethod、mixin の override、enum 定数の引数、p! の null の枝) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/861
- fix: Dart の mixin の中の super を適用の順で決まる呼び先に解決する by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/865
- fix: Dart のパターンを宣言する for の本体の呼び出しに辺を張る by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/867
- fix: graph calls の kind を Go と Dart で呼び出しの書き方に揃える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/868
- fix: G9 候補が 0 のインターフェース呼び出しを uncertainty として数える by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/866
### Dependencies
- chore: check-actions-security を v0.3.0 に更新する by @yagihash in https://github.com/yagihash/rivus/pull/734
- feat: rivus-bench を v0.3.0 に上げ、type / sink_type を読み、extra_unprobed を一覧で見分ける by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/871
- chore: rivus-bench を v0.4.0 に上げる(G10) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus/pull/874

## [v0.0.23](https://github.com/yagihash/rivus/compare/v0.0.22...v0.0.23) - 2026-11-27

## [v0.0.22](https://github.com/yagihash/rivus/compare/v0.0.21...v0.0.22) - 2026-11-27

### Bug Fixes
- taint: Rust のラッパー(Box など)の中身の型で impl を絞る(#242) by @yagihash in https://github.com/yagihash/rivus/pull/657

## [v0.0.21](https://github.com/yagihash/rivus/compare/v0.0.20...v0.0.21) - 2026-11-27

### Features
- Rust: Fn::call の絞り込みの出所の上限を 1024 にし、Dart の列挙の上限と分ける(#239) by @yagihash in https://github.com/yagihash/rivus/pull/641
- summary: value_candidates と dispatch_candidates_applied を足す(rivus.result/6) by @yagihash in https://github.com/yagihash/rivus/pull/642

## [v0.0.20](https://github.com/yagihash/rivus/compare/v0.0.19...v0.0.20) - 2026-11-26

### Features
- feat: ベンチと合格基準で extractor のハッシュが yes でないと失敗にする by @yagihash in https://github.com/yagihash/rivus/pull/539
- bench: Go の呼び出しの位置を IR と比べる道具(B(3) の Go の分) by @yagihash in https://github.com/yagihash/rivus/pull/564
- 合格基準のメモリの判定を 3 状態にする(PASS、余裕不足、FAIL) by @yagihash in https://github.com/yagihash/rivus/pull/572
- bench: Go のセルを 4 件足す(Dart にあって Go にない形) by @yagihash in https://github.com/yagihash/rivus/pull/568
- Rust の zoo: helper-overflow と conv の 2 セルを足す(PARITY 3 件) by @yagihash in https://github.com/yagihash/rivus/pull/585
- Rust のモデル 3 行と zoo の 3 セル(downcast_mut、retain、symlink) by @yagihash in https://github.com/yagihash/rivus/pull/587
- feat: summary.dart_version: 新しい Dart の sdk 指定を知らせる(result/5) by @yagihash in https://github.com/yagihash/rivus/pull/592
- Rust の zoo に callback_param のセル 3 つとルールを足す by @yagihash in https://github.com/yagihash/rivus/pull/598
- zoo: Dart の ptr-for-in を ptr-range-slice に改名し PARITY を付ける by @yagihash in https://github.com/yagihash/rivus/pull/601
- zoo: Dart のパッケージ 16 セルと range-func の @na(承認済み) by @yagihash in https://github.com/yagihash/rivus/pull/600
- Rust: 環境の alloc にクロージャの関数の ID を出し、コアは ID を先に引く(#233) by @yagihash in https://github.com/yagihash/rivus/pull/610
- feat: 組み込みの sources と sinks だけを外す -no-builtin-sources-sinks を足す by @yagihash in https://github.com/yagihash/rivus/pull/621
### Bug Fixes
- fix: sink の site を、calls: の行に渡された関数参照から作る by @yagihash in https://github.com/yagihash/rivus/pull/538
- 子の stderr の制御文字を除去する(SBX-4) by @yagihash in https://github.com/yagihash/rivus/pull/565
- sandbox の待ち方を堅くする(WaitDelay、取り消しの区別、mountable、取得段階の環境) by @yagihash in https://github.com/yagihash/rivus/pull/566
- 取得元の検査を、全ての Cargo.toml に当てる(Cargo.lock も TOML として読む) by @yagihash in https://github.com/yagihash/rivus/pull/567
- 取得元の検査: 外を指すシンボリックリンクのディレクトリと、外へ出る path 依存を拒否 by @yagihash in https://github.com/yagihash/rivus/pull/575
- seccomp: 拒否リストの番号に上限を置き、超える call は ENOSYS by @yagihash in https://github.com/yagihash/rivus/pull/579
- sandbox: 外の inode を内へ持ち込む link / rename のプローブ by @yagihash in https://github.com/yagihash/rivus/pull/580
- sanitizeForTerminal: 双方向の制御文字とゼロ幅の文字を可視にする by @yagihash in https://github.com/yagihash/rivus/pull/581
- sites: Rust のクロージャを callback_param の関数として引く(#231) by @yagihash in https://github.com/yagihash/rivus/pull/596
- fix: merge-pr.sh が main-ci の check を名指しで要求する(G1) by @yagihash in https://github.com/yagihash/rivus/pull/595
- test: TestThreadCPU を負荷に左右されない形にする(#220) by @yagihash in https://github.com/yagihash/rivus/pull/602

## [v0.0.19](https://github.com/yagihash/rivus/compare/v0.0.18...v0.0.19) - 2026-11-25

### Features
- feat: Dart の Iterable.singleWhere と expand に calls: の行を足す by @yagihash in https://github.com/yagihash/rivus/pull/534
- feat: リリースにソースの tarball を足し、tap の url をそれに替える by @yagihash in https://github.com/yagihash/rivus/pull/536
- feat: 解析の前に extractor のソースのハッシュを読んで照合し、記録する by @yagihash in https://github.com/yagihash/rivus/pull/537

## [v0.0.18](https://github.com/yagihash/rivus/compare/v0.0.17...v0.0.18) - 2026-11-25

### Features
- bench: rustypaste の truth と detect を足す(CVE-2026-90774、INFO) by @yagihash in https://github.com/yagihash/rivus/pull/524
- feat: Dart の標準ライブラリと collection の関数値を取る API に calls: を足す(#216) by @yagihash in https://github.com/yagihash/rivus/pull/525
- feat: extractor のソースのハッシュを、ビルドのときに埋める(ADR-126) by @yagihash in https://github.com/yagihash/rivus/pull/529
- test: 関数値を受けて呼ぶ API のセルを足す(to_later、to_sort、to_lib_call) by @yagihash in https://github.com/yagihash/rivus/pull/530
- bench: --graph-check を zoo-rust に広げる(手元、macOS、隔離の下) by @yagihash in https://github.com/yagihash/rivus/pull/533
- feat: Dart の sort、reduce、fold の関数にリストの要素を渡す(#221) by @yagihash in https://github.com/yagihash/rivus/pull/532
- ci: Rust の extractor のビルドにソースのハッシュを渡す by @yagihash in https://github.com/yagihash/rivus/pull/531
### Bug Fixes
- fix: バージョンの違う extractor の IR を読まずに止める(#109) by @yagihash in https://github.com/yagihash/rivus/pull/527

## [v0.0.17](https://github.com/yagihash/rivus/compare/v0.0.16...v0.0.17) - 2026-11-25

### Features
- model: dart:io の Link.create / createSync の target を sink にする by @yagihash in https://github.com/yagihash/rivus/pull/504
- bench: Rust の INFO の行(shlex 1.3.0)を合格基準の道具に足す by @yagihash in https://github.com/yagihash/rivus/pull/505
- ci: main-ci は main の CI を待たず、失敗の記録が無ければ success にする by @yagihash in https://github.com/yagihash/rivus/pull/513
- bench: rustypaste を INFO の対象として足し、最新の main で測る by @yagihash in https://github.com/yagihash/rivus/pull/508
- feat: rivus cache list / clean -older-than(課題 #199 の一部) by @yagihash in https://github.com/yagihash/rivus/pull/522
### Bug Fixes
- fix: irspill が大きな位置の数を読み戻せず解析が止まるのを直す by @yagihash in https://github.com/yagihash/rivus/pull/515
- fix: cpos の offset を 64 ビットにし、行 21,475 以降の手順のスニペットを守る by @yagihash in https://github.com/yagihash/rivus/pull/521
- fix: 読む対象が無いときは、結果を出さず、エラー(1)で終わる by @yagihash in https://github.com/yagihash/rivus/pull/520

## [v0.0.16](https://github.com/yagihash/rivus/compare/v0.0.15...v0.0.16) - 2026-11-25

### Features
- ci: Actions の lint(ghalint、actionlint)を ci.yml のジョブにして ci-ok に入れる by @yagihash in https://github.com/yagihash/rivus/pull/496
- taint: 関数値を FUNC の要素で運ぶ(Dart、#210 段階 1) by @yagihash in https://github.com/yagihash/rivus/pull/475
- scripts: 断るパスの一覧を .github/guardrail-paths に集め、merge-pr.sh が読む by @yagihash in https://github.com/yagihash/rivus/pull/489
- ci: main の CI の結果を PR の commit status(main-ci)にする by @yagihash in https://github.com/yagihash/rivus/pull/488
- taint: scc_coarsened の文言に、通った依存の関数、深さ 0 の意味、確かめ方を入れる by @yagihash in https://github.com/yagihash/rivus/pull/481
- taint: 粗く解いた SCC の構造化した項目と、finding の through_coarsened_scc を足す by @yagihash in https://github.com/yagihash/rivus/pull/490
- taint: 巨大な SCC の安全網を既定で有効にする(-scc-coarsen、既定 5,500、ADR-124) by @yagihash in https://github.com/yagihash/rivus/pull/491
- bench: dart-synth にサイズ F(依存へ関数値を渡す形)を足す by @yagihash in https://github.com/yagihash/rivus/pull/501
- taint: applySummary の割り当てを減らす(結果は変えない) by @yagihash in https://github.com/yagihash/rivus/pull/474
- bench: コストの退行の警告(G12)を compare.sh と PR の CI に足す by @yagihash in https://github.com/yagihash/rivus/pull/502
### Bug Fixes
- taint: クロージャが捕まえた引数への書き込みを、Go でも要約に出す(TestDogfood の流れの喪失) by @yagihash in https://github.com/yagihash/rivus/pull/494
- cmd/rivus: sidesOf のグローバルな map を mutex で守る(TestOffByDefaultFlags の競合) by @yagihash in https://github.com/yagihash/rivus/pull/497
- bench: graph-check の収束しないだけの場合を終了コード 4 にし、zoo-go だけ CI で許す by @yagihash in https://github.com/yagihash/rivus/pull/498

## [v0.0.15](https://github.com/yagihash/rivus/compare/v0.0.14...v0.0.15) - 2026-11-24

### Features
- irspill: ディスクの Source(DiskSource)と、Go の Emit を足す(B1a。まだ繋がない) by @yagihash in https://github.com/yagihash/rivus/pull/413
- perf: Go の IR を Put 経由でディスクに書く(B1b。内部の切り替えあり) by @yagihash in https://github.com/yagihash/rivus/pull/414
- bench: 合格基準の A と C を測る道具に対応する(memos-4gib、gitea、検出 score) by @yagihash in https://github.com/yagihash/rivus/pull/418
- bench: --cost-check で memos-4gib も見られるようにし、古い passline-ledger を消す by @yagihash in https://github.com/yagihash/rivus/pull/419
- bench: compare.sh --graph-check で、前後のグラフの表現の同一を見る by @yagihash in https://github.com/yagihash/rivus/pull/421
- perf: Dart と Rust の IR を 1 行ずつ Put する(B2。内部の切り替えあり) by @yagihash in https://github.com/yagihash/rivus/pull/422
- perf: IR の読む回数を減らし、valuecalls の保持に上限をつける(B3) by @yagihash in https://github.com/yagihash/rivus/pull/427
- ci: bench のテストを PR のジョブに足し、graph-check を定期の実行に足す by @yagihash in https://github.com/yagihash/rivus/pull/429
- perf: IR をディスクに書いて読む形を既定にする(B4) by @yagihash in https://github.com/yagihash/rivus/pull/430
- taint: SCC の反復ごとに要約のダンプを書く内部の口を足す by @yagihash in https://github.com/yagihash/rivus/pull/433
- bench: dart_services の依存の版を、pubspec.lock で固定する by @yagihash in https://github.com/yagihash/rivus/pull/435
- taint: 大きな SCC の計算済みの state を、commit のあとに手放す(A が通る) by @yagihash in https://github.com/yagihash/rivus/pull/436
- taint: SCC の反復ごとのダンプに、出力のキー別の内訳を足す by @yagihash in https://github.com/yagihash/rivus/pull/440
- taint: SCC の反復ごとのダンプに、出力の完全なパスの上位を足す by @yagihash in https://github.com/yagihash/rivus/pull/442
- goir: Extract の経路を 1 つにする(lifted を使わない経路を消す。課題 #201) by @yagihash in https://github.com/yagihash/rivus/pull/452
- ci: Dart の extractor のテスト(dart test)を CI で回す by @yagihash in https://github.com/yagihash/rivus/pull/464
- bench: --graph-check に findings と uncertainties の順序のままの比較を足す by @yagihash in https://github.com/yagihash/rivus/pull/472
- taint: -resolve-func-values と関数値の別の通しを消す by @yagihash in https://github.com/yagihash/rivus/pull/469
- bench: --graph-check を Dart に広げる(収束しない対象は NOT CONVERGED、#211) by @yagihash in https://github.com/yagihash/rivus/pull/473
- taint: 大きい SCC は、依存の関数を最初から深さ 0 で解く入口(ADR-124、#187) by @yagihash in https://github.com/yagihash/rivus/pull/470
- bench: 時間を測る実行に負荷とプロセスを記録し、判定は 3 回の中央値にする by @yagihash in https://github.com/yagihash/rivus/pull/480
### Bug Fixes
- test: Rust のテストが、共有の場所に CARGO_HOME を作らないようにする by @yagihash in https://github.com/yagihash/rivus/pull/423
- goir: debug extract の IR の `$bound` の候補を、解析と同じにして揺れをなくす by @yagihash in https://github.com/yagihash/rivus/pull/425
- merge-pr.sh: チェックが全部終わって失敗が無いこと(ci-ok が pass)を確かめる by @yagihash in https://github.com/yagihash/rivus/pull/439
- dart: getter の呼びの候補に、同名の setter の本体を入れない by @yagihash in https://github.com/yagihash/rivus/pull/446
- dart: 演算子のメンバ名の鍵を壊さない(== は空の鍵、<= は <、[]= は [] に混ざっていた) by @yagihash in https://github.com/yagihash/rivus/pull/448
- dart: super.x と super の演算子、添字を静的な呼びにする by @yagihash in https://github.com/yagihash/rivus/pull/449
- bench: 観測した呼び出しの照合(Dart)の誤判定 3 つを直す(no_edge 92 → 80) by @yagihash in https://github.com/yagihash/rivus/pull/451
- dart: 継承した実装(mixin、上位クラス)への interface 呼び出しの候補を足す by @yagihash in https://github.com/yagihash/rivus/pull/453
- merge-pr.sh: 承認の日付つきの Zoo-Loosened の PR は、CI が通っていれば開発者がマージできる by @yagihash in https://github.com/yagihash/rivus/pull/455
- cmd: extractor のコマンドの値を、空白を含むパスと引用符で分ける(課題 #200) by @yagihash in https://github.com/yagihash/rivus/pull/459
- dart: extractor の dart test が test/sample を拾わないようにする(課題 #204) by @yagihash in https://github.com/yagihash/rivus/pull/463
- valuecalls: 返したクロージャを呼ぶ形を呼び出しごとにたどる(Dart、#78) by @yagihash in https://github.com/yagihash/rivus/pull/465
- valuecalls: コールバックのコールバックの呼び出しをもう一度解決する(Dart、#81) by @yagihash in https://github.com/yagihash/rivus/pull/466
- valuecalls: 代入し直した変数のセルの load をたどる(Dart、根 I) by @yagihash in https://github.com/yagihash/rivus/pull/471
- model: path/filepath.Walk のコールバックに root を 3 つの引数とも渡す(model-diff の MISS) by @yagihash in https://github.com/yagihash/rivus/pull/485
- model: dart:io の FileSystemEntity.path を足す(package:file の委譲で流れが注記なしで消える、#213) by @yagihash in https://github.com/yagihash/rivus/pull/486
- model: net/url.URL.Port の MISS に non-payload の miss-reviewed を付ける by @yagihash in https://github.com/yagihash/rivus/pull/487
- bench: graph-check に -func-timeout 24h を付け、時計に依存する実行を LOAD DEPENDENT と示す by @yagihash in https://github.com/yagihash/rivus/pull/492

## [v0.0.14](https://github.com/yagihash/rivus/compare/v0.0.13...v0.0.14) - 2026-11-23

### Features
- perf: Texts が依存の構文木を持たず、位置だけを持つ by @yagihash in https://github.com/yagihash/rivus/pull/401
- flags: 既定で off の機能の一覧を、コードとテストで持つ by @yagihash in https://github.com/yagihash/rivus/pull/400
- perf: lifted を NaiveForm より先に作って手放す(B の土台) by @yagihash in https://github.com/yagihash/rivus/pull/402
- accept: Go の extractor の受け入れ条件のテストの部品を足す by @yagihash in https://github.com/yagihash/rivus/pull/404
- accept: 読み込みの順を変えて、結果が同じことを確かめるテスト by @yagihash in https://github.com/yagihash/rivus/pull/409
- ir: Source を入れ、IR を読む側をその口に通す(B0。結果は同一) by @yagihash in https://github.com/yagihash/rivus/pull/410
- sites: IRRef.Func を関数の参照(ID と通し番号)に替える(B0) by @yagihash in https://github.com/yagihash/rivus/pull/411
- accept: 解析の finding、uncertainty、呼び出しのエッジを比較するテスト by @yagihash in https://github.com/yagihash/rivus/pull/412
### Bug Fixes
- goir: 同名の型の印を、読み込みの順に依らない形にする by @yagihash in https://github.com/yagihash/rivus/pull/403
- gossa: 関数の並べ替えの決め手を、Pos の数でなく位置にする by @yagihash in https://github.com/yagihash/rivus/pull/408

## [v0.0.13](https://github.com/yagihash/rivus/compare/v0.0.12...v0.0.13) - 2026-11-23

### Features
- 決定論のテストで収束を要求し、compare.py に完全でない実行の印を出す by @yagihash in https://github.com/yagihash/rivus/pull/361
- 関数ごとの打ち切りも、完全でない解析(終了コード 4)として扱う by @yagihash in https://github.com/yagihash/rivus/pull/365
- summary にメモリの最大と GC の割合を足す。models coverage に incomplete を出す by @yagihash in https://github.com/yagihash/rivus/pull/359
- 重い測定の記録を 1 つの台帳(bench/heavy-ledger.tsv)にまとめる by @yagihash in https://github.com/yagihash/rivus/pull/366
- sg: 同じ内容の InstrInfo を 1 つにまとめて、生きているヒープを減らす by @yagihash in https://github.com/yagihash/rivus/pull/367
- taint: 経路の段の記録を小さくして、生きているヒープを減らす by @yagihash in https://github.com/yagihash/rivus/pull/371
- 経路の段に、畳んだ出力から作った段の注記(out_widened)を付ける by @yagihash in https://github.com/yagihash/rivus/pull/370
- summary に、生きているヒープの最大(live_heap_max_bytes)を足す by @yagihash in https://github.com/yagihash/rivus/pull/372
- IR に char_read の属性を足し、isCharRead を属性と今の判定の 2 段にする by @yagihash in https://github.com/yagihash/rivus/pull/374
- bench: 規模を変えたときの、段ごとの生きている量の伸びを測る道具 by @yagihash in https://github.com/yagihash/rivus/pull/380
- bench: Go の zoo で、実行して観測したエッジと静的グラフを照合する(observed-edges) by @yagihash in https://github.com/yagihash/rivus/pull/381
- stats に、関数ごとの作業量(adds)の分布を足す(動作は変えない) by @yagihash in https://github.com/yagihash/rivus/pull/382
- goir: 読み込みの山を下げる(ブロックの配列をちょうどの大きさに、変換が済んだ関数の SSA を手放す) by @yagihash in https://github.com/yagihash/rivus/pull/383
- 合格基準の「検出」を、場所で判定する(memos)。検出と終わることを別の条件に by @yagihash in https://github.com/yagihash/rivus/pull/387
- goir: lifted な SSA を、変換の前に表へ直して手放す(読み込みのフェーズ) by @yagihash in https://github.com/yagihash/rivus/pull/391
- 暫定の注記: 依存の中で文字を 1 文字ずつ読んで止まった流れを、呼び出しの側に注記として出す by @yagihash in https://github.com/yagihash/rivus/pull/388
- フラグ -char-taint(既定 off): 文字として読んだ値を、文字列に戻る所まで運ぶ(Go) by @yagihash in https://github.com/yagihash/rivus/pull/389
- irspill: IR の符号化と保存(名前のない一時ファイル)を足す。まだ繋がない by @yagihash in https://github.com/yagihash/rivus/pull/397
### Bug Fixes
- Dart: ローカル関数が自分の名前で自分を呼ぶ形を、自分を作り直して扱う(#196) by @yagihash in https://github.com/yagihash/rivus/pull/377
- Dart: クロージャの中で、取り込んだ変数を呼ぶ形の候補を、クロージャを作った所からたどる(#99) by @yagihash in https://github.com/yagihash/rivus/pull/390

## [v0.0.12](https://github.com/yagihash/rivus/compare/v0.0.11...v0.0.12) - 2026-11-23

### Features
- zoo のゲート: Rust の lib.rs のマークを見る。@todo(PARITY)は承認なしで通す by @yagihash in https://github.com/yagihash/rivus/pull/336
- 完全でない解析(時間切れ、未収束)は、結果を出したうえで終了コード 4 で終わる by @yagihash in https://github.com/yagihash/rivus/pull/353
- 問い合わせ(query、resolve)の出力の最上位に、incomplete と incomplete_reasons を出す by @yagihash in https://github.com/yagihash/rivus/pull/356
- -max-memory を足し、指定がないときのメモリの上限を物理メモリの 1/4 にする by @yagihash in https://github.com/yagihash/rivus/pull/354
### Dependencies
- fix(deps): update dependency path to ^1.9.1 by @renovate[bot] in https://github.com/yagihash/rivus/pull/345
- chore(deps): update actions/setup-go action to v7.1.0 by @renovate[bot] in https://github.com/yagihash/rivus/pull/347
- fix(deps): update golang.org/x packages by @renovate[bot] in https://github.com/yagihash/rivus/pull/348
- chore(deps): lock file maintenance by @renovate[bot] in https://github.com/yagihash/rivus/pull/351
- renovate: minimumReleaseAge を 3 日から 7 日にする by @yagihash in https://github.com/yagihash/rivus/pull/352
- fix(deps): update dependency yaml to ^3.1.4 by @renovate[bot] in https://github.com/yagihash/rivus/pull/346
- renovate: Rust の nightly を Renovate で更新する。日付が必要でない記述は、日付を消す by @yagihash in https://github.com/yagihash/rivus/pull/355
- renovate: 同じ値を 2 つのマネージャが見ている 2 か所(Rust の nightly、Dart の SDK)を、1 つにする by @yagihash in https://github.com/yagihash/rivus/pull/357
- chore(deps): update dependency ubuntu to v26 by @renovate[bot] in https://github.com/yagihash/rivus/pull/349
- chore(deps): pin go module directive to 1.27.4 by @renovate[bot] in https://github.com/yagihash/rivus/pull/343
- fix(deps): update module go.yaml.in/yaml/v3 to v4 by @renovate[bot] in https://github.com/yagihash/rivus/pull/350

## [v0.0.11](https://github.com/yagihash/rivus/compare/v0.0.10...v0.0.11) - 2026-11-23

### Features
- feat(model): 一括採用の展開(段階 2)。決定から行を決まった形で生成する by @yagihash in https://github.com/yagihash/rivus/pull/278
- feat(model): 層 1 の resource_name の語に base、head、tag を足す by @yagihash in https://github.com/yagihash/rivus/pull/279
- feat: make merge で、開発者がマージしてよい PR だけをマージする by @yagihash in https://github.com/yagihash/rivus/pull/280
- ci: main の実行の取り消し、zoo-loosened、darwin の vet、文書のテストの穴を直す by @yagihash in https://github.com/yagihash/rivus/pull/283
- feat(model-diff): Rust のモデルの行の綴りを、extractor の綴りと照合する(ローカル) by @yagihash in https://github.com/yagihash/rivus/pull/284
- test: 追跡されたファイルに実行ファイルと 1 MB を超えるものがないことを確かめる by @yagihash in https://github.com/yagihash/rivus/pull/289
- bench: 依存の重い対象のベンチと LEDGER を足し、エンジン側のコストの状況をまとめる by @yagihash in https://github.com/yagihash/rivus/pull/292
- bench: memos と dart_services を対象に足し、合格の線を 1 行で出す by @yagihash in https://github.com/yagihash/rivus/pull/293
- bench: Dart の的を cocoon app_dart にして、合格の線と起動の案内を足す by @yagihash in https://github.com/yagihash/rivus/pull/296
- feat: ポインタの別名で近似した経路の finding に、不確実性の注記を付ける by @yagihash in https://github.com/yagihash/rivus/pull/295
- test: 変更したモデルのパッケージに差分テストを PR で回し、pure・sanitizer・source の行も比べる by @yagihash in https://github.com/yagihash/rivus/pull/291
- bench: 合格の線の検出を脆弱性の単位にし、位置の単位の数を並べて出す by @yagihash in https://github.com/yagihash/rivus/pull/301
- feat: 依存の関数だけアクセスパスの深さを下げる実験(フラグ、既定は変えない)と、診断を足す by @yagihash in https://github.com/yagihash/rivus/pull/302
- feat(model): アーカイブのエントリ名を source にする(Go の標準ライブラリと Dart の tar) by @yagihash in https://github.com/yagihash/rivus/pull/303
- feat(model): package:archive の 3.x の配置の行を足す by @yagihash in https://github.com/yagihash/rivus/pull/304
- bench: Dart の検出の的に archive(CVE-2023-39139)を足す by @yagihash in https://github.com/yagihash/rivus/pull/306
- bench: 時計で止めた関数がある実行を、合格の線の収束に数えない by @yagihash in https://github.com/yagihash/rivus/pull/310
- feat: 値がアクセスパスの切れた所を通ったとき、その段に注記(access_path_truncated)を付ける by @yagihash in https://github.com/yagihash/rivus/pull/309
- bench: 合格の線のメモリを終了時のピークにし、見張りと記録を分ける by @yagihash in https://github.com/yagihash/rivus/pull/313
- bench: 合格のメモリをプロセスの木の合計にし、本体のピークと並べて記録する by @yagihash in https://github.com/yagihash/rivus/pull/315
- bench: 検出の条件を detected と quiet_after_fix に分ける(#293 のマージのあとに push して入らなかった分の作り直し) by @yagihash in https://github.com/yagihash/rivus/pull/319
- tooling: マージ済みの PR のブランチへの push を、pre-push のフックで止める by @yagihash in https://github.com/yagihash/rivus/pull/320
- feat: 依存の関数のアクセスパスの深さの既定を 2 にする(自分のコードは 3 のまま。`-dep-k 3` で前の動作) by @yagihash in https://github.com/yagihash/rivus/pull/316
- tooling: compare.sh に時間とメモリの前後を足し、エンジンの PR の決まりに入れる by @yagihash in https://github.com/yagihash/rivus/pull/322
- マージの道具は、main の最新の CI が失敗しているとマージしない by @yagihash in https://github.com/yagihash/rivus/pull/326
- 重い実行の道具は、マシン全体で 1 つのロックを取る by @yagihash in https://github.com/yagihash/rivus/pull/327
- zoo: #290 の近くの形(添字のスライス、range のスライス、値のコピー)のセルを足す by @yagihash in https://github.com/yagihash/rivus/pull/330
- perf: 解析の割り当てを減らす(結果は変えない) by @yagihash in https://github.com/yagihash/rivus/pull/321
- 出力の widening を、不確実性 out_limit: と stats に記録する(#186 の 1) by @yagihash in https://github.com/yagihash/rivus/pull/332
- feat: 数値の型で汚染を止めた場所を、関数ごとに summary に出す by @yagihash in https://github.com/yagihash/rivus/pull/312
### Bug Fixes
- fix: 同じ module と path 依存のパッケージを、プロジェクトとして扱う by @yagihash in https://github.com/yagihash/rivus/pull/287
- fix: 結果が 2 つ以上ある命令で得たポインタ経由の書き込みを追う by @yagihash in https://github.com/yagihash/rivus/pull/290
- fix(model): pure の行の流れを本体に合わせ、確認できない行を減らす by @yagihash in https://github.com/yagihash/rivus/pull/298
- fix: 関数値を渡した、モデルのない呼び出しで、返り値が結果に届くと見なす by @yagihash in https://github.com/yagihash/rivus/pull/297
- fix(model): sanitizer の効く範囲を種類ごとに分け、コールバックを持つ pure の行を直す by @yagihash in https://github.com/yagihash/rivus/pull/294
- test: 1 文字ずつ読み書きするコードの流れの見逃しを、zoo のセルと課題に固定する by @yagihash in https://github.com/yagihash/rivus/pull/311
- main の CI を直す: TestScaleSynth の期待値を直し、PR でも実行する by @yagihash in https://github.com/yagihash/rivus/pull/324
- 解析する関数の集合を閉じる: 実行ごとに変わっていた標準ライブラリの関数をそろえる by @yagihash in https://github.com/yagihash/rivus/pull/329

## [v0.0.10](https://github.com/yagihash/rivus/compare/v0.0.9...v0.0.10) - 2026-11-23

### Features
- feat(model): まとめての採用(adopt_rules)の書式とローダー(段階 1) by @yagihash in https://github.com/yagihash/rivus/pull/267
- feat(model): まとめた行の decision に、重なった決定の id を全部書く by @yagihash in https://github.com/yagihash/rivus/pull/270
- ci: test のジョブを、arm64 の Linux のランナーで動かす by @yagihash in https://github.com/yagihash/rivus/pull/274
- perf(test): 重いテストの、同じ解析や exe のコンパイルの繰り返しを減らす by @yagihash in https://github.com/yagihash/rivus/pull/275

## [v0.0.9](https://github.com/yagihash/rivus/compare/v0.0.8...v0.0.9) - 2026-11-23

### Features
- feat: Rust でも summary.unverified_versions を出す(Cargo.lock から。#162 を閉じる) by @yagihash in https://github.com/yagihash/rivus/pull/237
- feat(model): make model に -gen-skeleton を足す(Go の骨組みとセルのテンプレートを生成する。段階 2) by @yagihash in https://github.com/yagihash/rivus/pull/238
- feat: Dart でも summary.unverified_versions を出す(pubspec.lock から。#162 の Dart の分) by @yagihash in https://github.com/yagihash/rivus/pull/236
- feat(model): 骨組みの生成を、モデルの行が指すものだけに絞る by @yagihash in https://github.com/yagihash/rivus/pull/241
- feat(model): モデルを作る手順のコマンド(段階 1。Go だけ)と rejected: の節 by @yagihash in https://github.com/yagihash/rivus/pull/233
- feat(model): dio の MultipartFile.fromFile と fromFileSync を path_traversal の sink にする by @yagihash in https://github.com/yagihash/rivus/pull/245
- ci: rust のジョブのテストを -v で実行する(テストごとの時間を測るため) by @yagihash in https://github.com/yagihash/rivus/pull/250
- perf: Dart の extractor を、コンパイルした実行ファイルで動かす(テストと利用者の起動の時間を減らす) by @yagihash in https://github.com/yagihash/rivus/pull/252
- feat(rust): 宣言のあるパッケージの本体を extractor が読まない(Rust の段階 4) by @yagihash in https://github.com/yagihash/rivus/pull/254
- chore: make check に TestDogfood を足す(capture_unbound の上限を、push の前に知る) by @yagihash in https://github.com/yagihash/rivus/pull/253
- feat(model): make model を Dart にも広げる(段階 1) by @yagihash in https://github.com/yagihash/rivus/pull/243
- feat(model): dart の googleapis の BigQuery で、テーブルのビュー、マテリアライズドビュー、ルーチンの SQL を sql_injection の sink にする by @yagihash in https://github.com/yagihash/rivus/pull/257
- feat: analyze にカテゴリで finding を含める・外すフラグを足す(外した件数は summary に出す) by @yagihash in https://github.com/yagihash/rivus/pull/259
- test(model): dart github の RepositorySlug の見逃しを @miss のセルにする by @yagihash in https://github.com/yagihash/rivus/pull/258
- ci: test、dart、rust のジョブを 1 種類のシャードにまとめ、どのテストも 1 回だけ実行する by @yagihash in https://github.com/yagihash/rivus/pull/260
### Bug Fixes
- fix: 確認していないバージョンの照合を、言語ごとの記録とだけ行う by @yagihash in https://github.com/yagihash/rivus/pull/240
- fix: サンドボックスの下で Rust のビルドスクリプトが動くように、DEVELOPER_DIR をコマンドラインツールに向ける by @yagihash in https://github.com/yagihash/rivus/pull/256

## [v0.0.8](https://github.com/yagihash/rivus/compare/v0.0.7...v0.0.8) - 2026-11-23

### Features
- feat: 差分テスト(段階 1)。bench/model-diff と make model-diff(Go と Dart) by @yagihash in https://github.com/yagihash/rivus/pull/186
- feat: 宣言のあるパッケージの本体を、extractor が読まない(Go と Dart。段階 4、ADR-105) by @yagihash in https://github.com/yagihash/rivus/pull/191
- fix: body_replaced_packages の functions の意味を段階で変えない(functions_declared を分ける)。ADR-105 と設計の実測を直す by @yagihash in https://github.com/yagihash/rivus/pull/193
- feat: モデルのファイルの verified_versions を、ローダーのフィールドにする(rivus models versions) by @yagihash in https://github.com/yagihash/rivus/pull/192
- feat: source の新しい種類 callback_param(渡された関数の引数が source。段階 1、ADR-106) by @yagihash in https://github.com/yagihash/rivus/pull/197
- feat(zoo): 外部のパッケージのセルを、ディレクトリから列挙する(Go と Rust)。Dart の pubspec を生成物にする by @yagihash in https://github.com/yagihash/rivus/pull/198
- shelf_router: ハンドラの追加の引数を callback_param の source にする(#181 の @miss を解消) by @yagihash in https://github.com/yagihash/rivus/pull/199
- feat: callback_param が引けなかった登録を summary に出す(callback_param_unresolved) by @yagihash in https://github.com/yagihash/rivus/pull/200
- feat(model): dart dio の組み込みモデル by @yagihash in https://github.com/yagihash/rivus/pull/202
- feat(model): go gin の組み込みモデル(例から昇格) by @yagihash in https://github.com/yagihash/rivus/pull/208
- feat(zoo): 外部のパッケージの骨組みが zoo-mark で記録する(Go と Rust) by @yagihash in https://github.com/yagihash/rivus/pull/209
- feat(model): dart shelf のモデルを広げる by @yagihash in https://github.com/yagihash/rivus/pull/207
- feat: パッケージの calls: の行を、実行でなく zoo のセルで確認する(checked_by: cell) by @yagihash in https://github.com/yagihash/rivus/pull/206
- feat(model): dart github の組み込みモデル by @yagihash in https://github.com/yagihash/rivus/pull/212
- feat(model): rust actix-web の組み込みモデル(例から昇格) by @yagihash in https://github.com/yagihash/rivus/pull/204
- feat(model): rust axum のモデルを広げる by @yagihash in https://github.com/yagihash/rivus/pull/213
- feat(model): go cloud.google.com/go/storage の組み込みモデル by @yagihash in https://github.com/yagihash/rivus/pull/214
- feat(model): go jmoiron/sqlx のモデルを広げる by @yagihash in https://github.com/yagihash/rivus/pull/216
- feat(model): rust google-cloud-storage の組み込みモデル by @yagihash in https://github.com/yagihash/rivus/pull/217
- feat(model): dart googleapis_auth の組み込みモデル by @yagihash in https://github.com/yagihash/rivus/pull/222
- feat(model): rust octocrab の組み込みモデル by @yagihash in https://github.com/yagihash/rivus/pull/224
- fix(sites): Rust の型名(`::` 区切り)で `kind: field` の source のキーを作る(#161) by @yagihash in https://github.com/yagihash/rivus/pull/230
- feat(zoo): Dart の骨組みを依存として読む(--dep-dir)。dart-github の kind: field の source を検出にする by @yagihash in https://github.com/yagihash/rivus/pull/231
- feat(rust): extractor が変換で落ちた関数を飛ばして続ける(fn_skipped、summary.functions_skipped、ADR-109。課題 #160 の (b)) by @yagihash in https://github.com/yagihash/rivus/pull/226
- feat(model): Go のモデルの行に、module の path の major を `/v*` と書けるようにする by @yagihash in https://github.com/yagihash/rivus/pull/228
- feat: 確認していない major / バージョンに当てたとき、summary.unverified_versions に出す(Go。#228 のあと) by @yagihash in https://github.com/yagihash/rivus/pull/229
- feat(model): go google/go-github の組み込みモデル by @yagihash in https://github.com/yagihash/rivus/pull/225
- # chore: rust-web.yaml をパッケージごとのファイルに分ける by @yagihash in https://github.com/yagihash/rivus/pull/235
### Bug Fixes
- test: dead-allow の「一致した」指摘を、通常は記録だけにする(モデルの PR が共有の .dead-allow を直さなくてよい) by @yagihash in https://github.com/yagihash/rivus/pull/187
- fix(model): 差分テストで見つかった標準ライブラリのモデルの MISS を直す(json、url、flag、template ほか)。miss-reviewed の注釈 by @yagihash in https://github.com/yagihash/rivus/pull/195
- fix(model): 差分テストの続き。miss-reviewed を種類つきに絞る、写しのビルド(wasm)の修正、標準ライブラリのモデルの追加の修正(課題 #150〜#155) by @yagihash in https://github.com/yagihash/rivus/pull/201
- fix(model): database/sql の Conn と Tx.Prepare の SQL 文字列を sink にする by @yagihash in https://github.com/yagihash/rivus/pull/219
- fix(rust): 依存のクレートのコンパイルで落ちたとき、クレート名とバージョン、依存の側で落ちたこと、-no-deps を出す(課題 #160 の (a)) by @yagihash in https://github.com/yagihash/rivus/pull/220
- feat(model): 標準ライブラリ os の、行がない関数に行を足す by @yagihash in https://github.com/yagihash/rivus/pull/223

## [v0.0.7](https://github.com/yagihash/rivus/compare/v0.0.6...v0.0.7) - 2026-11-22

### Features
- feat: -pass-stats で、finding の注記が集中するシンボルの上位と、動的な呼び出しの候補の数の分布を出す by @yagihash in https://github.com/yagihash/rivus/pull/156
- feat(model): package:http の Client の組み込みモデル(dart-http.yaml)と、委譲のクリーク全体をモデルで切る基準(ADR-098) by @yagihash in https://github.com/yagihash/rivus/pull/160
- feat(model): Google Cloud の Dart のクライアントの組み込みモデル(dart-gcp.yaml: Storage、Pub/Sub、Datastore、BigQuery の sink) by @yagihash in https://github.com/yagihash/rivus/pull/162
- feat(model): 名前つき引数を指す sink(named:)と、1 つのシンボルの複数カテゴリの sink(課題 #139、#140) by @yagihash in https://github.com/yagihash/rivus/pull/169
- feat: summary.dependency_sites で「依存の中の source と sink は探していない」ことを言う(ADR-099)。言い回しの規則の追加 by @yagihash in https://github.com/yagihash/rivus/pull/165
- feat: finding に categories(同じ位置を読む行の全部のカテゴリ)を足す。flows / sources の named を課題 #145 にする by @yagihash in https://github.com/yagihash/rivus/pull/176
- chore: モデルの PR が並んで出ても conflict しない置き方(marks.d、dead-allow の分割、cases.dart の生成、課題の model-*)と、ゲートの @ref の確認 by @yagihash in https://github.com/yagihash/rivus/pull/178
- feat: パッケージ単位の宣言(body_replaced_packages)。モデルが代わりをするパッケージは、解析の前に本体を落とす(段階 2、ADR-100) by @yagihash in https://github.com/yagihash/rivus/pull/179
### Bug Fixes
- fix: origin が builtin でないモデルの pure と、結果に届かない flows が流れを消した場所を、suppressions に記録する by @yagihash in https://github.com/yagihash/rivus/pull/161
- fix: models coverage のテンプレートと組み込みの行で、複数の戻り値の関数に to: results を使う(to: result は最初の戻り値だけ) by @yagihash in https://github.com/yagihash/rivus/pull/163
- fix: models coverage のテンプレートで、インターフェース、slice、map のレシーバへの書き込みの行も書く by @yagihash in https://github.com/yagihash/rivus/pull/164
- fix(ci): zoo-loosened を merge-base との差分で見て、新しいセルの @sink(none) / @miss / @fp の行の追加は承認の行を求めない by @yagihash in https://github.com/yagihash/rivus/pull/167

## [v0.0.6](https://github.com/yagihash/rivus/compare/v0.0.5...v0.0.6) - 2026-11-22

### Features
- feat: -pass-stats の summary_sizes に、source の箇所の広がりと、グローバルが持つ要素の数を足す by @yagihash in https://github.com/yagihash/rivus/pull/153
- feat: rivus completion zsh(コマンドの表から生成する zsh の補完。サブコマンドとフラグに自動で追従する) by @yagihash in https://github.com/yagihash/rivus/pull/155
### Bug Fixes
- fix: -h はどのコマンドでも終了コード 0 にする(課題 #131) by @yagihash in https://github.com/yagihash/rivus/pull/152

## [v0.0.5](https://github.com/yagihash/rivus/compare/v0.0.4...v0.0.5) - 2026-11-22

### Features
- feat: index -taint の既定の書き先を利用者のキャッシュにする(互換性を壊す)と、graph が記録された -rules を使う by @yagihash in https://github.com/yagihash/rivus/pull/149
- feat: -pass-stats に、要約の大きさの分布と、要素の内訳(stats.summary_sizes)を足す by @yagihash in https://github.com/yagihash/rivus/pull/150
### Bug Fixes
- fix: rivus sites が analyze と同じ言語の選択を通す(Dart と Rust のディレクトリが空の結果にならない) by @yagihash in https://github.com/yagihash/rivus/pull/145
- fix(dart): dart pub get をしていない(または古い)パッケージを、標準エラーの専用の 1 行で言う by @yagihash in https://github.com/yagihash/rivus/pull/151

## [v0.0.4](https://github.com/yagihash/rivus/compare/v0.0.3...v0.0.4) - 2026-11-22

### Features
- feat: -resolve-func-values(候補 0 件の値の呼び出しに、関数値のパスで候補を補う。既定 off) by @yagihash in https://github.com/yagihash/rivus/pull/120
- feat: -resolve-func-values で補った辺を索引に入れ、-timeout を全部の回で共有する by @yagihash in https://github.com/yagihash/rivus/pull/126
- feat: -pass-stats-top と -pass-stats-sort、最大の SCC のパッケージ別の内訳、巨大な SCC の中でも -timeout を効かせる by @yagihash in https://github.com/yagihash/rivus/pull/135
- feat: rivus extract を rivus debug extract に移し、-h は普段使うフラグだけを出す by @yagihash in https://github.com/yagihash/rivus/pull/136
### Bug Fixes
- fix(dart): 複数のパッケージの親を -C に指しても、依存が package: の ID で解析される(サイレントな読み落とし) by @yagihash in https://github.com/yagihash/rivus/pull/133
- fix(dart): 許可の外の依存を読まなかったことを、summary.unread と標準エラーに出す by @yagihash in https://github.com/yagihash/rivus/pull/139
- fix(dart): 同じ依存の 2 つのバージョンの報告に、どちらが読まれて解析されたかを書く by @yagihash in https://github.com/yagihash/rivus/pull/140

## [v0.0.3](https://github.com/yagihash/rivus/compare/v0.0.2...v0.0.3) - 2026-11-22

## [v0.0.2](https://github.com/yagihash/rivus/compare/v0.0.1...v0.0.2) - 2026-11-22

### Features
- feat: -lang なし(auto)でも、聞いたうえで Rust を読む。読まなかった言語は結果に残す by @yagihash in https://github.com/yagihash/rivus/pull/107
### Bug Fixes
- fix(taint): -workers 1 も SCC を回ごとに解析し、出力が -workers に依らないようにする(#96) by @yagihash in https://github.com/yagihash/rivus/pull/101
### Dependencies
- ci: Renovate を設定する(Go・Rust・Dart の依存と Actions) by @yagihash in https://github.com/yagihash/rivus/pull/106

## [v0.0.1](https://github.com/yagihash/rivus/commits/v0.0.1) - 2026-11-22
