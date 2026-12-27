package absorbwhole

// The mark of a value whose type is forgotten (Elem.whole) crosses any number of calls. A name says how the value comes
// back (Ret: as the result, Arg: written through a parameter, Clo: through a closure), what is done with it (Opaque: a
// function that is not read, Move: a function with a moves row, Plain: nothing, the value keeps its type), how many calls
// are crossed (0: all in one function) and which field is read. TestWholeMarkCrossesCalls reads this file with
// absorbwhole.go as the module zz.

// Move is a function with a moves row.
func Move(s any) any { return nil }

func retOpaque1(b *Box) any { return opaque(b) }

func argOpaque1(b *Box, dst *any) { *dst = opaque(b) }

func cloOpaque1(b *Box) any {
	f := func() any { return opaque(b) }
	return f()
}

func retOpaque2(b *Box) any { return retOpaque1(b) }

func argOpaque2(b *Box, dst *any) { argOpaque1(b, dst) }

func cloOpaque2(b *Box) any {
	f := func() any { return cloOpaque1(b) }
	return f()
}

func retOpaque3(b *Box) any { return retOpaque2(b) }

func argOpaque3(b *Box, dst *any) { argOpaque2(b, dst) }

func cloOpaque3(b *Box) any {
	f := func() any { return cloOpaque2(b) }
	return f()
}

func retOpaque0Host() { Out(opaque(Get()).(*Box).Host) }

func argOpaque0Host() {
	var r any
	dst := &r
	*dst = opaque(Get())
	Out(r.(*Box).Host)
}

func cloOpaque0Host() {
	b := Get()
	fn := func() any { return opaque(b) }
	Out(fn().(*Box).Host)
}

func retOpaque1Host() { Out(retOpaque1(Get()).(*Box).Host) }

func argOpaque1Host() {
	var r any
	argOpaque1(Get(), &r)
	Out(r.(*Box).Host)
}

func cloOpaque1Host() { Out(cloOpaque1(Get()).(*Box).Host) }

func retOpaque2Host() { Out(retOpaque2(Get()).(*Box).Host) }

func argOpaque2Host() {
	var r any
	argOpaque2(Get(), &r)
	Out(r.(*Box).Host)
}

func cloOpaque2Host() { Out(cloOpaque2(Get()).(*Box).Host) }

func retOpaque3Host() { Out(retOpaque3(Get()).(*Box).Host) }

func argOpaque3Host() {
	var r any
	argOpaque3(Get(), &r)
	Out(r.(*Box).Host)
}

func cloOpaque3Host() { Out(cloOpaque3(Get()).(*Box).Host) }

func retOpaque0Path() { Out(opaque(Get()).(*Box).Path) }

func argOpaque0Path() {
	var r any
	dst := &r
	*dst = opaque(Get())
	Out(r.(*Box).Path)
}

func cloOpaque0Path() {
	b := Get()
	fn := func() any { return opaque(b) }
	Out(fn().(*Box).Path)
}

func retOpaque1Path() { Out(retOpaque1(Get()).(*Box).Path) }

func argOpaque1Path() {
	var r any
	argOpaque1(Get(), &r)
	Out(r.(*Box).Path)
}

func cloOpaque1Path() { Out(cloOpaque1(Get()).(*Box).Path) }

func retOpaque2Path() { Out(retOpaque2(Get()).(*Box).Path) }

func argOpaque2Path() {
	var r any
	argOpaque2(Get(), &r)
	Out(r.(*Box).Path)
}

func cloOpaque2Path() { Out(cloOpaque2(Get()).(*Box).Path) }

func retOpaque3Path() { Out(retOpaque3(Get()).(*Box).Path) }

func argOpaque3Path() {
	var r any
	argOpaque3(Get(), &r)
	Out(r.(*Box).Path)
}

func cloOpaque3Path() { Out(cloOpaque3(Get()).(*Box).Path) }

func retMove1(b *Box) any { return Move(b) }

func argMove1(b *Box, dst *any) { *dst = Move(b) }

func cloMove1(b *Box) any {
	f := func() any { return Move(b) }
	return f()
}

func retMove2(b *Box) any { return retMove1(b) }

func argMove2(b *Box, dst *any) { argMove1(b, dst) }

func cloMove2(b *Box) any {
	f := func() any { return cloMove1(b) }
	return f()
}

func retMove3(b *Box) any { return retMove2(b) }

func argMove3(b *Box, dst *any) { argMove2(b, dst) }

func cloMove3(b *Box) any {
	f := func() any { return cloMove2(b) }
	return f()
}

func retMove0Host() { Out(Move(Get()).(*Box).Host) }

func argMove0Host() {
	var r any
	dst := &r
	*dst = Move(Get())
	Out(r.(*Box).Host)
}

func cloMove0Host() {
	b := Get()
	fn := func() any { return Move(b) }
	Out(fn().(*Box).Host)
}

func retMove1Host() { Out(retMove1(Get()).(*Box).Host) }

func argMove1Host() {
	var r any
	argMove1(Get(), &r)
	Out(r.(*Box).Host)
}

func cloMove1Host() { Out(cloMove1(Get()).(*Box).Host) }

func retMove2Host() { Out(retMove2(Get()).(*Box).Host) }

func argMove2Host() {
	var r any
	argMove2(Get(), &r)
	Out(r.(*Box).Host)
}

func cloMove2Host() { Out(cloMove2(Get()).(*Box).Host) }

func retMove3Host() { Out(retMove3(Get()).(*Box).Host) }

func argMove3Host() {
	var r any
	argMove3(Get(), &r)
	Out(r.(*Box).Host)
}

func cloMove3Host() { Out(cloMove3(Get()).(*Box).Host) }

func retMove0Path() { Out(Move(Get()).(*Box).Path) }

func argMove0Path() {
	var r any
	dst := &r
	*dst = Move(Get())
	Out(r.(*Box).Path)
}

func cloMove0Path() {
	b := Get()
	fn := func() any { return Move(b) }
	Out(fn().(*Box).Path)
}

func retMove1Path() { Out(retMove1(Get()).(*Box).Path) }

func argMove1Path() {
	var r any
	argMove1(Get(), &r)
	Out(r.(*Box).Path)
}

func cloMove1Path() { Out(cloMove1(Get()).(*Box).Path) }

func retMove2Path() { Out(retMove2(Get()).(*Box).Path) }

func argMove2Path() {
	var r any
	argMove2(Get(), &r)
	Out(r.(*Box).Path)
}

func cloMove2Path() { Out(cloMove2(Get()).(*Box).Path) }

func retMove3Path() { Out(retMove3(Get()).(*Box).Path) }

func argMove3Path() {
	var r any
	argMove3(Get(), &r)
	Out(r.(*Box).Path)
}

func cloMove3Path() { Out(cloMove3(Get()).(*Box).Path) }

func retPlain1(b *Box) any { return any(b) }

func argPlain1(b *Box, dst *any) { *dst = any(b) }

func cloPlain1(b *Box) any {
	f := func() any { return any(b) }
	return f()
}

func retPlain2(b *Box) any { return retPlain1(b) }

func argPlain2(b *Box, dst *any) { argPlain1(b, dst) }

func cloPlain2(b *Box) any {
	f := func() any { return cloPlain1(b) }
	return f()
}

func retPlain3(b *Box) any { return retPlain2(b) }

func argPlain3(b *Box, dst *any) { argPlain2(b, dst) }

func cloPlain3(b *Box) any {
	f := func() any { return cloPlain2(b) }
	return f()
}

func retPlain0Host() { Out(any(Get()).(*Box).Host) }

func argPlain0Host() {
	var r any
	dst := &r
	*dst = any(Get())
	Out(r.(*Box).Host)
}

func cloPlain0Host() {
	b := Get()
	fn := func() any { return any(b) }
	Out(fn().(*Box).Host)
}

func retPlain1Host() { Out(retPlain1(Get()).(*Box).Host) }

func argPlain1Host() {
	var r any
	argPlain1(Get(), &r)
	Out(r.(*Box).Host)
}

func cloPlain1Host() { Out(cloPlain1(Get()).(*Box).Host) }

func retPlain2Host() { Out(retPlain2(Get()).(*Box).Host) }

func argPlain2Host() {
	var r any
	argPlain2(Get(), &r)
	Out(r.(*Box).Host)
}

func cloPlain2Host() { Out(cloPlain2(Get()).(*Box).Host) }

func retPlain3Host() { Out(retPlain3(Get()).(*Box).Host) }

func argPlain3Host() {
	var r any
	argPlain3(Get(), &r)
	Out(r.(*Box).Host)
}

func cloPlain3Host() { Out(cloPlain3(Get()).(*Box).Host) }

func retPlain0Path() { Out(any(Get()).(*Box).Path) }

func argPlain0Path() {
	var r any
	dst := &r
	*dst = any(Get())
	Out(r.(*Box).Path)
}

func cloPlain0Path() {
	b := Get()
	fn := func() any { return any(b) }
	Out(fn().(*Box).Path)
}

func retPlain1Path() { Out(retPlain1(Get()).(*Box).Path) }

func argPlain1Path() {
	var r any
	argPlain1(Get(), &r)
	Out(r.(*Box).Path)
}

func cloPlain1Path() { Out(cloPlain1(Get()).(*Box).Path) }

func retPlain2Path() { Out(retPlain2(Get()).(*Box).Path) }

func argPlain2Path() {
	var r any
	argPlain2(Get(), &r)
	Out(r.(*Box).Path)
}

func cloPlain2Path() { Out(cloPlain2(Get()).(*Box).Path) }

func retPlain3Path() { Out(retPlain3(Get()).(*Box).Path) }

func argPlain3Path() {
	var r any
	argPlain3(Get(), &r)
	Out(r.(*Box).Path)
}

func cloPlain3Path() { Out(cloPlain3(Get()).(*Box).Path) }

// What a deferred function collects from recover() is marked too: recArg writes it through a parameter, and the frame
// that deferred it has what was thrown.
func recArg(dst *any) { *dst = opaque(recover()) }

func recFrame() (r any) {
	defer recArg(&r)
	panic(Get())
}

func recFrame0Host() { Out(recFrame().(*Box).Host) }

func recFrame0Path() { Out(recFrame().(*Box).Path) }
