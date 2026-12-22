package main

func load0(vals []int) {
	vals[0] = source(0)
	vals[1] = source(1)
	vals[2] = source(2)
	vals[3] = source(3)
	vals[4] = source(4)
	vals[5] = source(5)
	vals[6] = source(6)
	vals[7] = source(7)
	vals[8] = source(8)
	vals[9] = source(9)
	vals[10] = source(10)
	vals[11] = source(11)
}

func build0(h *Hub, objs []any) {
	o0 := &Obj0{next: &Obj0{next: &Obj0{next: &Obj0{}}}}
	objs[0] = o0
	hook0(h, o0)
	o1 := &Obj1{next: &Obj1{next: &Obj1{next: &Obj1{}}}}
	objs[1] = o1
	hook1(h, o1)
	o2 := &Obj2{next: &Obj2{next: &Obj2{next: &Obj2{}}}}
	objs[2] = o2
	hook2(h, o2)
	o3 := &Obj3{next: &Obj3{next: &Obj3{next: &Obj3{}}}}
	objs[3] = o3
	hook3(h, o3)
	o4 := &Obj4{next: &Obj4{next: &Obj4{next: &Obj4{}}}}
	objs[4] = o4
	hook4(h, o4)
	o5 := &Obj5{next: &Obj5{next: &Obj5{next: &Obj5{}}}}
	objs[5] = o5
	hook5(h, o5)
	o6 := &Obj6{next: &Obj6{next: &Obj6{next: &Obj6{}}}}
	objs[6] = o6
	hook6(h, o6)
	o7 := &Obj7{next: &Obj7{next: &Obj7{next: &Obj7{}}}}
	objs[7] = o7
	hook7(h, o7)
	o8 := &Obj8{next: &Obj8{next: &Obj8{next: &Obj8{}}}}
	objs[8] = o8
	hook8(h, o8)
	o9 := &Obj9{next: &Obj9{next: &Obj9{next: &Obj9{}}}}
	objs[9] = o9
	hook9(h, o9)
	o10 := &Obj10{next: &Obj10{next: &Obj10{next: &Obj10{}}}}
	objs[10] = o10
	hook10(h, o10)
	o11 := &Obj11{next: &Obj11{next: &Obj11{next: &Obj11{}}}}
	objs[11] = o11
	hook11(h, o11)
}

func check0(objs []any) {
	o0 := objs[0].(*Obj0)
	sink(0, o0.next.next.next.val)
	sink(12, o0.next.next.next.spare)
	o1 := objs[1].(*Obj1)
	sink(1, o1.next.next.next.val)
	sink(13, o1.next.next.next.spare)
	o2 := objs[2].(*Obj2)
	sink(2, o2.next.next.next.val)
	sink(14, o2.next.next.next.spare)
	o3 := objs[3].(*Obj3)
	sink(3, o3.next.next.next.val)
	sink(15, o3.next.next.next.spare)
	o4 := objs[4].(*Obj4)
	sink(4, o4.next.next.next.val)
	sink(16, o4.next.next.next.spare)
	o5 := objs[5].(*Obj5)
	sink(5, o5.next.next.next.val)
	sink(17, o5.next.next.next.spare)
	o6 := objs[6].(*Obj6)
	sink(6, o6.next.next.next.val)
	sink(18, o6.next.next.next.spare)
	o7 := objs[7].(*Obj7)
	sink(7, o7.next.next.next.val)
	sink(19, o7.next.next.next.spare)
	o8 := objs[8].(*Obj8)
	sink(8, o8.next.next.next.val)
	sink(20, o8.next.next.next.spare)
	o9 := objs[9].(*Obj9)
	sink(9, o9.next.next.next.val)
	sink(21, o9.next.next.next.spare)
	o10 := objs[10].(*Obj10)
	sink(10, o10.next.next.next.val)
	sink(22, o10.next.next.next.spare)
	o11 := objs[11].(*Obj11)
	sink(11, o11.next.next.next.val)
	sink(23, o11.next.next.next.spare)
}

func s_load0(vals []string) {
	vals[0] = sourceString(0)
	vals[1] = sourceString(1)
	vals[2] = sourceString(2)
	vals[3] = sourceString(3)
	vals[4] = sourceString(4)
	vals[5] = sourceString(5)
	vals[6] = sourceString(6)
	vals[7] = sourceString(7)
	vals[8] = sourceString(8)
	vals[9] = sourceString(9)
	vals[10] = sourceString(10)
	vals[11] = sourceString(11)
}

func s_build0(h *s_Hub, objs []any) {
	o0 := &s_Obj0{next: &s_Obj0{next: &s_Obj0{next: &s_Obj0{}}}}
	objs[0] = o0
	s_hook0(h, o0)
	o1 := &s_Obj1{next: &s_Obj1{next: &s_Obj1{next: &s_Obj1{}}}}
	objs[1] = o1
	s_hook1(h, o1)
	o2 := &s_Obj2{next: &s_Obj2{next: &s_Obj2{next: &s_Obj2{}}}}
	objs[2] = o2
	s_hook2(h, o2)
	o3 := &s_Obj3{next: &s_Obj3{next: &s_Obj3{next: &s_Obj3{}}}}
	objs[3] = o3
	s_hook3(h, o3)
	o4 := &s_Obj4{next: &s_Obj4{next: &s_Obj4{next: &s_Obj4{}}}}
	objs[4] = o4
	s_hook4(h, o4)
	o5 := &s_Obj5{next: &s_Obj5{next: &s_Obj5{next: &s_Obj5{}}}}
	objs[5] = o5
	s_hook5(h, o5)
	o6 := &s_Obj6{next: &s_Obj6{next: &s_Obj6{next: &s_Obj6{}}}}
	objs[6] = o6
	s_hook6(h, o6)
	o7 := &s_Obj7{next: &s_Obj7{next: &s_Obj7{next: &s_Obj7{}}}}
	objs[7] = o7
	s_hook7(h, o7)
	o8 := &s_Obj8{next: &s_Obj8{next: &s_Obj8{next: &s_Obj8{}}}}
	objs[8] = o8
	s_hook8(h, o8)
	o9 := &s_Obj9{next: &s_Obj9{next: &s_Obj9{next: &s_Obj9{}}}}
	objs[9] = o9
	s_hook9(h, o9)
	o10 := &s_Obj10{next: &s_Obj10{next: &s_Obj10{next: &s_Obj10{}}}}
	objs[10] = o10
	s_hook10(h, o10)
	o11 := &s_Obj11{next: &s_Obj11{next: &s_Obj11{next: &s_Obj11{}}}}
	objs[11] = o11
	s_hook11(h, o11)
}

func s_check0(objs []any) {
	o0 := objs[0].(*s_Obj0)
	sinkString(0, o0.next.next.next.val)
	sinkString(12, o0.next.next.next.spare)
	o1 := objs[1].(*s_Obj1)
	sinkString(1, o1.next.next.next.val)
	sinkString(13, o1.next.next.next.spare)
	o2 := objs[2].(*s_Obj2)
	sinkString(2, o2.next.next.next.val)
	sinkString(14, o2.next.next.next.spare)
	o3 := objs[3].(*s_Obj3)
	sinkString(3, o3.next.next.next.val)
	sinkString(15, o3.next.next.next.spare)
	o4 := objs[4].(*s_Obj4)
	sinkString(4, o4.next.next.next.val)
	sinkString(16, o4.next.next.next.spare)
	o5 := objs[5].(*s_Obj5)
	sinkString(5, o5.next.next.next.val)
	sinkString(17, o5.next.next.next.spare)
	o6 := objs[6].(*s_Obj6)
	sinkString(6, o6.next.next.next.val)
	sinkString(18, o6.next.next.next.spare)
	o7 := objs[7].(*s_Obj7)
	sinkString(7, o7.next.next.next.val)
	sinkString(19, o7.next.next.next.spare)
	o8 := objs[8].(*s_Obj8)
	sinkString(8, o8.next.next.next.val)
	sinkString(20, o8.next.next.next.spare)
	o9 := objs[9].(*s_Obj9)
	sinkString(9, o9.next.next.next.val)
	sinkString(21, o9.next.next.next.spare)
	o10 := objs[10].(*s_Obj10)
	sinkString(10, o10.next.next.next.val)
	sinkString(22, o10.next.next.next.spare)
	o11 := objs[11].(*s_Obj11)
	sinkString(11, o11.next.next.next.val)
	sinkString(23, o11.next.next.next.spare)
}
