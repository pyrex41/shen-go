package main

import . "github.com/pyrex41/shen-go/kl"

var YaccMain = MakeNative(func(__e *ControlFlow) {
tmp17512 := MakeNative(func(__e *ControlFlow) {
V112 := __e.Get(1)
_ = V112
V113 := __e.Get(2)
_ = V113
tmp17513 := Call(__e, V112, V113)


let__17374 := tmp17513
_ = let__17374

tmp17520 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17374)


if True == tmp17520 {
__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(MakeString("parse failure\n"))
}
__typedArg0 := MakeString("parse failure\n")
return Call(__e, PrimFunc(symsimple_1error), __typedArg0)
})())
return
} else {
tmp17518 := Call(__e, PrimFunc(symshen_4partial_1parse_1failure_2), let__17374)


if True == tmp17518 {
tmp17514 := Call(__e, PrimFunc(symshen_4in_1_6), let__17374)


tmp17515 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symset) {
return PrimSet(symshen_4_dresidue_d, tmp17514)
}
__typedArg0 := symshen_4_dresidue_d
__typedArg1 := tmp17514
return Call(__e, PrimFunc(symset), __typedArg0, __typedArg1)
})()

_ = tmp17515

tmp17516 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symvalue) {
return PrimValue(symshen_4_dresidue_d)
}
__typedArg0 := symshen_4_dresidue_d
return Call(__e, PrimFunc(symvalue), __typedArg0)
})()

__e.TailApply(PrimFunc(symshen_4raise_1syntax_1error), tmp17516)
return


} else {
__e.TailApply(PrimFunc(symshen_4_5_1out), let__17374)
return
}


}


}, 2)

tmp17521 := Call(__e, ns2_1set, symcompile, tmp17512)


_ = tmp17521

tmp17522 := MakeNative(func(__e *ControlFlow) {
V115 := __e.Get(1)
_ = V115
tmp17523 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symvalue) {
return PrimValue(sym_dmaximum_1print_1sequence_1size_d)
}
__typedArg0 := sym_dmaximum_1print_1sequence_1size_d
return Call(__e, PrimFunc(symvalue), __typedArg0)
})()

tmp17524 := Call(__e, PrimFunc(symshen_4syntax_1error_1message), tmp17523, MakeInteger(0), V115)


tmp17526 := Call(__e, PrimFunc(symshen_4proc_1nl), (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcn) {
__typedS0, __typedOK0 := TypedString(MakeString("syntax error here: "))
__typedS1, __typedOK1 := TypedString(tmp17524)
if __typedOK0 && __typedOK1 && HasCanonicalPrimitiveBinding(symcn) {
return TypedMaterializeString((__typedS0 + __typedS1))
}}
__typedArg0 := MakeString("syntax error here: ")
__typedArg1 := tmp17524
return Call(__e, PrimFunc(symcn), __typedArg0, __typedArg1)
})())


__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(tmp17526)
}
__typedArg0 := tmp17526
return Call(__e, PrimFunc(symsimple_1error), __typedArg0)
})())
return


}, 1)

tmp17527 := Call(__e, ns2_1set, symshen_4raise_1syntax_1error, tmp17522)


_ = tmp17527

tmp17528 := MakeNative(func(__e *ControlFlow) {
V123 := __e.Get(1)
_ = V123
V124 := __e.Get(2)
_ = V124
V125 := __e.Get(3)
_ = V125
tmp17539 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, V125)
}
__typedArg0 := Nil
__typedArg1 := V125
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp17539 {
__e.Return(MakeString("\n"))
return
} else {
tmp17537 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(V123, V124)
}
__typedArg0 := V123
__typedArg1 := V124
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp17537 {
__e.Return(MakeString("...etc \n"))
return
} else {
tmp17535 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V125)
}
__typedArg0 := V125
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

if True == tmp17535 {
tmp17529 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V125)
}
__typedArg0 := V125
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp17530 := Call(__e, PrimFunc(symshen_4app), tmp17529, MakeString(" "), symshen_4s)


tmp17531 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_7) {
__typedN0, __typedOK0 := TypedFloat64(V124)
__typedN1, __typedOK1 := TypedFloat64(MakeNumber(1))
if __typedOK0 && __typedOK1 && HasCanonicalPrimitiveBinding(sym_7) {
return TypedMaterializeNumber((__typedN0 + __typedN1))
}}
__typedArg0 := V124
__typedArg1 := MakeInteger(1)
return Call(__e, PrimFunc(sym_7), __typedArg0, __typedArg1)
})()

tmp17532 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V125)
}
__typedArg0 := V125
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17533 := Call(__e, PrimFunc(symshen_4syntax_1error_1message), V123, tmp17531, tmp17532)


__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcn) {
__typedS0, __typedOK0 := TypedString(tmp17530)
__typedS1, __typedOK1 := TypedString(tmp17533)
if __typedOK0 && __typedOK1 && HasCanonicalPrimitiveBinding(symcn) {
return TypedMaterializeString((__typedS0 + __typedS1))
}}
__typedArg0 := tmp17530
__typedArg1 := tmp17533
return Call(__e, PrimFunc(symcn), __typedArg0, __typedArg1)
})())
return


} else {
__e.TailApply(PrimFunc(symshen_4f_1error), symshen_4syntax_1error_1message)
return
}


}


}


}, 3)

tmp17540 := Call(__e, ns2_1set, symshen_4syntax_1error_1message, tmp17528)


_ = tmp17540

tmp17541 := MakeNative(func(__e *ControlFlow) {
V126 := __e.Get(1)
_ = V126
tmp17542 := Call(__e, PrimFunc(symfail))


__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(V126, tmp17542)
}
__typedArg0 := V126
__typedArg1 := tmp17542
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})())
return


}, 1)

tmp17543 := Call(__e, ns2_1set, symshen_4parse_1failure_2, tmp17541)


_ = tmp17543

tmp17544 := MakeNative(func(__e *ControlFlow) {
V127 := __e.Get(1)
_ = V127
tmp17545 := Call(__e, PrimFunc(symshen_4in_1_6), V127)


__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp17545)
}
__typedArg0 := tmp17545
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})())
return


}, 1)

tmp17546 := Call(__e, ns2_1set, symshen_4partial_1parse_1failure_2, tmp17544)


_ = tmp17546

tmp17547 := MakeNative(func(__e *ControlFlow) {
V130 := __e.Get(1)
_ = V130
tmp17560 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V130)
}
__typedArg0 := V130
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17551 Obj

if True == tmp17560 {
tmp17558 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V130)
}
__typedArg0 := V130
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17559 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp17558)
}
__typedArg0 := tmp17558
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17553 Obj

if True == tmp17559 {
tmp17555 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V130)
}
__typedArg0 := V130
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17556 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp17555)
}
__typedArg0 := tmp17555
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17557 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp17556)
}
__typedArg0 := Nil
__typedArg1 := tmp17556
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres17554 Obj

if True == tmp17557 {
ifres17554 = True


} else {
ifres17554 = False


}

ifres17553 = ifres17554


} else {
ifres17553 = False


}

var ifres17552 Obj

if True == ifres17553 {
ifres17552 = True


} else {
ifres17552 = False


}

ifres17551 = ifres17552


} else {
ifres17551 = False


}

if True == ifres17551 {
tmp17548 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V130)
}
__typedArg0 := V130
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp17548)
}
__typedArg0 := tmp17548
return Call(__e, PrimFunc(symhd), __typedArg0)
})())
return


} else {
tmp17549 := Call(__e, PrimFunc(symshen_4app), V130, MakeString(" is not a YACC stream\n"), symshen_4s)


__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(tmp17549)
}
__typedArg0 := tmp17549
return Call(__e, PrimFunc(symsimple_1error), __typedArg0)
})())
return


}


}, 1)

tmp17561 := Call(__e, ns2_1set, symshen_4objectcode, tmp17547)


_ = tmp17561

tmp17562 := MakeNative(func(__e *ControlFlow) {
V131 := __e.Get(1)
_ = V131
tmp17563 := MakeNative(func(__e *ControlFlow) {
Z132 := __e.Get(1)
_ = Z132
__e.TailApply(PrimFunc(symshen_4_5yacc_6), Z132)
return
}, 1)

__e.TailApply(PrimFunc(symcompile), tmp17563, V131)
return


}, 1)

tmp17564 := Call(__e, ns2_1set, symshen_4yacc_1_6shen, tmp17562)


_ = tmp17564

tmp17565 := MakeNative(func(__e *ControlFlow) {
V133 := __e.Get(1)
_ = V133
tmp17592 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V133)
}
__typedArg0 := V133
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17566 Obj

if True == tmp17592 {
tmp17567 := Call(__e, PrimFunc(symhead), V133)


let__17376 := tmp17567
_ = let__17376

tmp17568 := Call(__e, PrimFunc(symtail), V133)


let__17377 := tmp17568
_ = let__17377

tmp17569 := Call(__e, PrimFunc(symshen_4_5yaccsig_6), let__17377)


let__17378 := tmp17569
_ = let__17378

tmp17590 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17378)


var ifres17570 Obj

if True == tmp17590 {
tmp17571 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17570 = tmp17571


} else {
tmp17572 := Call(__e, PrimFunc(symshen_4_5_1out), let__17378)


let__17379 := tmp17572
_ = let__17379

tmp17573 := Call(__e, PrimFunc(symshen_4in_1_6), let__17378)


let__17380 := tmp17573
_ = let__17380

tmp17574 := Call(__e, PrimFunc(symshen_4_5c_1rules_6), let__17380)


let__17381 := tmp17574
_ = let__17381

tmp17589 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17381)


var ifres17575 Obj

if True == tmp17589 {
tmp17576 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17575 = tmp17576


} else {
tmp17577 := Call(__e, PrimFunc(symshen_4_5_1out), let__17381)


let__17382 := tmp17577
_ = let__17382

tmp17578 := Call(__e, PrimFunc(symshen_4in_1_6), let__17381)


let__17383 := tmp17578
_ = let__17383

tmp17579 := Call(__e, PrimFunc(symgensym), symS)


let__17384 := tmp17579
_ = let__17384

tmp17580 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17376, Nil)
}
__typedArg0 := let__17376
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17581 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symdefine, tmp17580)
}
__typedArg0 := symdefine
__typedArg1 := tmp17580
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17582 := Call(__e, PrimFunc(symshen_4c_1rules_1_6shen), let__17379, let__17384, let__17382)


tmp17583 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp17582, Nil)
}
__typedArg0 := tmp17582
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17584 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(sym_1_6, tmp17583)
}
__typedArg0 := sym_1_6
__typedArg1 := tmp17583
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17585 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17384, tmp17584)
}
__typedArg0 := let__17384
__typedArg1 := tmp17584
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17586 := Call(__e, PrimFunc(symappend), let__17379, tmp17585)


tmp17587 := Call(__e, PrimFunc(symappend), tmp17581, tmp17586)


let__17385 := tmp17587
_ = let__17385

tmp17588 := Call(__e, PrimFunc(symshen_4comb), let__17383, let__17385)


ifres17575 = tmp17588


}

ifres17570 = ifres17575


}

ifres17566 = ifres17570


} else {
tmp17591 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17566 = tmp17591


}

let__17375 := ifres17566
_ = let__17375

tmp17594 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17375)


if True == tmp17594 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17375)
return
}


}, 1)

tmp17595 := Call(__e, ns2_1set, symshen_4_5yacc_6, tmp17565)


_ = tmp17595

tmp17596 := MakeNative(func(__e *ControlFlow) {
V145 := __e.Get(1)
_ = V145
tmp17653 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V145)
}
__typedArg0 := V145
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17597 Obj

if True == tmp17653 {
tmp17598 := Call(__e, PrimFunc(symhead), V145)


let__17387 := tmp17598
_ = let__17387

tmp17599 := Call(__e, PrimFunc(symtail), V145)


let__17388 := tmp17599
_ = let__17388

tmp17651 := Call(__e, PrimFunc(symshen_4ccons_2), let__17388)


var ifres17600 Obj

if True == tmp17651 {
tmp17601 := Call(__e, PrimFunc(symhead), let__17388)


let__17389 := tmp17601
_ = let__17389

tmp17602 := Call(__e, PrimFunc(symtail), let__17388)


let__17390 := tmp17602
_ = let__17390

tmp17649 := Call(__e, PrimFunc(symshen_4hds_a_2), let__17389, symlist)


var ifres17603 Obj

if True == tmp17649 {
tmp17604 := Call(__e, PrimFunc(symtail), let__17389)


let__17391 := tmp17604
_ = let__17391

tmp17647 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(let__17391)
}
__typedArg0 := let__17391
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17605 Obj

if True == tmp17647 {
tmp17606 := Call(__e, PrimFunc(symhead), let__17391)


let__17392 := tmp17606
_ = let__17392

tmp17607 := Call(__e, PrimFunc(symtail), let__17391)


let__17393 := tmp17607
_ = let__17393

tmp17608 := Call(__e, PrimFunc(sym_5end_6), let__17393)


let__17394 := tmp17608
_ = let__17394

tmp17645 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17394)


var ifres17609 Obj

if True == tmp17645 {
tmp17610 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17609 = tmp17610


} else {
tmp17611 := Call(__e, PrimFunc(symshen_4in_1_6), let__17394)


let__17395 := tmp17611
_ = let__17395

tmp17644 := Call(__e, PrimFunc(symshen_4hds_a_2), let__17390, sym_a_a_6)


var ifres17612 Obj

if True == tmp17644 {
tmp17613 := Call(__e, PrimFunc(symtail), let__17390)


let__17396 := tmp17613
_ = let__17396

tmp17642 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(let__17396)
}
__typedArg0 := let__17396
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17614 Obj

if True == tmp17642 {
tmp17615 := Call(__e, PrimFunc(symhead), let__17396)


let__17397 := tmp17615
_ = let__17397

tmp17616 := Call(__e, PrimFunc(symtail), let__17396)


let__17398 := tmp17616
_ = let__17398

tmp17640 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(let__17398)
}
__typedArg0 := let__17398
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17617 Obj

if True == tmp17640 {
tmp17618 := Call(__e, PrimFunc(symhead), let__17398)


let__17399 := tmp17618
_ = let__17399

tmp17619 := Call(__e, PrimFunc(symtail), let__17398)


let__17400 := tmp17619
_ = let__17400

tmp17638 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(sym_i, let__17387)
}
__typedArg0 := sym_i
__typedArg1 := let__17387
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres17635 Obj

if True == tmp17638 {
tmp17637 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(sym_j, let__17399)
}
__typedArg0 := sym_j
__typedArg1 := let__17399
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres17636 Obj

if True == tmp17637 {
ifres17636 = True


} else {
ifres17636 = False


}

ifres17635 = ifres17636


} else {
ifres17635 = False


}

var ifres17620 Obj

if True == ifres17635 {
tmp17621 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17392, Nil)
}
__typedArg0 := let__17392
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17622 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlist, tmp17621)
}
__typedArg0 := symlist
__typedArg1 := tmp17621
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17623 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17392, Nil)
}
__typedArg0 := let__17392
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17624 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlist, tmp17623)
}
__typedArg0 := symlist
__typedArg1 := tmp17623
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17625 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17397, Nil)
}
__typedArg0 := let__17397
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17626 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp17624, tmp17625)
}
__typedArg0 := tmp17624
__typedArg1 := tmp17625
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17627 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symstr, tmp17626)
}
__typedArg0 := symstr
__typedArg1 := tmp17626
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17628 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(sym_j, Nil)
}
__typedArg0 := sym_j
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17629 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp17627, tmp17628)
}
__typedArg0 := tmp17627
__typedArg1 := tmp17628
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17630 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(sym_1_1_6, tmp17629)
}
__typedArg0 := sym_1_1_6
__typedArg1 := tmp17629
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17631 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp17622, tmp17630)
}
__typedArg0 := tmp17622
__typedArg1 := tmp17630
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17632 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(sym_i, tmp17631)
}
__typedArg0 := sym_i
__typedArg1 := tmp17631
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17633 := Call(__e, PrimFunc(symshen_4comb), let__17400, tmp17632)


ifres17620 = tmp17633


} else {
tmp17634 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17620 = tmp17634


}

ifres17617 = ifres17620


} else {
tmp17639 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17617 = tmp17639


}

ifres17614 = ifres17617


} else {
tmp17641 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17614 = tmp17641


}

ifres17612 = ifres17614


} else {
tmp17643 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17612 = tmp17643


}

ifres17609 = ifres17612


}

ifres17605 = ifres17609


} else {
tmp17646 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17605 = tmp17646


}

ifres17603 = ifres17605


} else {
tmp17648 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17603 = tmp17648


}

ifres17600 = ifres17603


} else {
tmp17650 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17600 = tmp17650


}

ifres17597 = ifres17600


} else {
tmp17652 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17597 = tmp17652


}

let__17386 := ifres17597
_ = let__17386

tmp17663 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17386)


if True == tmp17663 {
tmp17654 := Call(__e, PrimFunc(sym_5e_6), V145)


let__17402 := tmp17654
_ = let__17402

tmp17659 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17402)


var ifres17655 Obj

if True == tmp17659 {
tmp17656 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17655 = tmp17656


} else {
tmp17657 := Call(__e, PrimFunc(symshen_4in_1_6), let__17402)


let__17403 := tmp17657
_ = let__17403

tmp17658 := Call(__e, PrimFunc(symshen_4comb), let__17403, Nil)


ifres17655 = tmp17658


}

let__17401 := ifres17655
_ = let__17401

tmp17661 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17401)


if True == tmp17661 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17401)
return
}


} else {
__e.Return(let__17386)
return
}


}, 1)

tmp17664 := Call(__e, ns2_1set, symshen_4_5yaccsig_6, tmp17596)


_ = tmp17664

tmp17665 := MakeNative(func(__e *ControlFlow) {
V164 := __e.Get(1)
_ = V164
tmp17666 := Call(__e, PrimFunc(symshen_4_5c_1rule_6), V164)


let__17405 := tmp17666
_ = let__17405

tmp17679 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17405)


var ifres17667 Obj

if True == tmp17679 {
tmp17668 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17667 = tmp17668


} else {
tmp17669 := Call(__e, PrimFunc(symshen_4_5_1out), let__17405)


let__17406 := tmp17669
_ = let__17406

tmp17670 := Call(__e, PrimFunc(symshen_4in_1_6), let__17405)


let__17407 := tmp17670
_ = let__17407

tmp17671 := Call(__e, PrimFunc(symshen_4_5c_1rules_6), let__17407)


let__17408 := tmp17671
_ = let__17408

tmp17678 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17408)


var ifres17672 Obj

if True == tmp17678 {
tmp17673 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17672 = tmp17673


} else {
tmp17674 := Call(__e, PrimFunc(symshen_4_5_1out), let__17408)


let__17409 := tmp17674
_ = let__17409

tmp17675 := Call(__e, PrimFunc(symshen_4in_1_6), let__17408)


let__17410 := tmp17675
_ = let__17410

tmp17676 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17406, let__17409)
}
__typedArg0 := let__17406
__typedArg1 := let__17409
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17677 := Call(__e, PrimFunc(symshen_4comb), let__17410, tmp17676)


ifres17672 = tmp17677


}

ifres17667 = ifres17672


}

let__17404 := ifres17667
_ = let__17404

tmp17695 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17404)


if True == tmp17695 {
tmp17680 := Call(__e, PrimFunc(sym_5_b_6), V164)


let__17412 := tmp17680
_ = let__17412

tmp17691 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17412)


var ifres17681 Obj

if True == tmp17691 {
tmp17682 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17681 = tmp17682


} else {
tmp17683 := Call(__e, PrimFunc(symshen_4_5_1out), let__17412)


let__17413 := tmp17683
_ = let__17413

tmp17684 := Call(__e, PrimFunc(symshen_4in_1_6), let__17412)


let__17414 := tmp17684
_ = let__17414

tmp17689 := Call(__e, PrimFunc(symempty_2), let__17413)


var ifres17685 Obj

if True == tmp17689 {
ifres17685 = Nil


} else {
tmp17686 := Call(__e, PrimFunc(symshen_4app), let__17413, MakeString("\n ..."), symshen_4r)


tmp17688 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcn) {
__typedS0, __typedOK0 := TypedString(MakeString("YACC syntax error here:\n "))
__typedS1, __typedOK1 := TypedString(tmp17686)
if __typedOK0 && __typedOK1 && HasCanonicalPrimitiveBinding(symcn) {
return TypedMaterializeString((__typedS0 + __typedS1))
}}
__typedArg0 := MakeString("YACC syntax error here:\n ")
__typedArg1 := tmp17686
return Call(__e, PrimFunc(symcn), __typedArg0, __typedArg1)
})())
}
__typedArg0 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcn) {
__typedS0, __typedOK0 := TypedString(MakeString("YACC syntax error here:\n "))
__typedS1, __typedOK1 := TypedString(tmp17686)
if __typedOK0 && __typedOK1 && HasCanonicalPrimitiveBinding(symcn) {
return TypedMaterializeString((__typedS0 + __typedS1))
}}
__typedArg0 := MakeString("YACC syntax error here:\n ")
__typedArg1 := tmp17686
return Call(__e, PrimFunc(symcn), __typedArg0, __typedArg1)
})()
return Call(__e, PrimFunc(symsimple_1error), __typedArg0)
})()

ifres17685 = tmp17688


}

tmp17690 := Call(__e, PrimFunc(symshen_4comb), let__17414, ifres17685)


ifres17681 = tmp17690


}

let__17411 := ifres17681
_ = let__17411

tmp17693 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17411)


if True == tmp17693 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17411)
return
}


} else {
__e.Return(let__17404)
return
}


}, 1)

tmp17696 := Call(__e, ns2_1set, symshen_4_5c_1rules_6, tmp17665)


_ = tmp17696

tmp17697 := MakeNative(func(__e *ControlFlow) {
V176 := __e.Get(1)
_ = V176
tmp17698 := Call(__e, PrimFunc(symshen_4_5syntax_6), V176)


let__17416 := tmp17698
_ = let__17416

tmp17717 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17416)


var ifres17699 Obj

if True == tmp17717 {
tmp17700 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17699 = tmp17700


} else {
tmp17701 := Call(__e, PrimFunc(symshen_4_5_1out), let__17416)


let__17417 := tmp17701
_ = let__17417

tmp17702 := Call(__e, PrimFunc(symshen_4in_1_6), let__17416)


let__17418 := tmp17702
_ = let__17418

tmp17703 := Call(__e, PrimFunc(symshen_4_5semantics_6), let__17418)


let__17419 := tmp17703
_ = let__17419

tmp17716 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17419)


var ifres17704 Obj

if True == tmp17716 {
tmp17705 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17704 = tmp17705


} else {
tmp17706 := Call(__e, PrimFunc(symshen_4_5_1out), let__17419)


let__17420 := tmp17706
_ = let__17420

tmp17707 := Call(__e, PrimFunc(symshen_4in_1_6), let__17419)


let__17421 := tmp17707
_ = let__17421

tmp17708 := Call(__e, PrimFunc(symshen_4_5sc_6), let__17421)


let__17422 := tmp17708
_ = let__17422

tmp17715 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17422)


var ifres17709 Obj

if True == tmp17715 {
tmp17710 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17709 = tmp17710


} else {
tmp17711 := Call(__e, PrimFunc(symshen_4in_1_6), let__17422)


let__17423 := tmp17711
_ = let__17423

tmp17712 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17420, Nil)
}
__typedArg0 := let__17420
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17713 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17417, tmp17712)
}
__typedArg0 := let__17417
__typedArg1 := tmp17712
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17714 := Call(__e, PrimFunc(symshen_4comb), let__17423, tmp17713)


ifres17709 = tmp17714


}

ifres17704 = ifres17709


}

ifres17699 = ifres17704


}

let__17415 := ifres17699
_ = let__17415

tmp17736 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17415)


if True == tmp17736 {
tmp17718 := Call(__e, PrimFunc(symshen_4_5syntax_6), V176)


let__17425 := tmp17718
_ = let__17425

tmp17732 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17425)


var ifres17719 Obj

if True == tmp17732 {
tmp17720 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17719 = tmp17720


} else {
tmp17721 := Call(__e, PrimFunc(symshen_4_5_1out), let__17425)


let__17426 := tmp17721
_ = let__17426

tmp17722 := Call(__e, PrimFunc(symshen_4in_1_6), let__17425)


let__17427 := tmp17722
_ = let__17427

tmp17723 := Call(__e, PrimFunc(symshen_4_5sc_6), let__17427)


let__17428 := tmp17723
_ = let__17428

tmp17731 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17428)


var ifres17724 Obj

if True == tmp17731 {
tmp17725 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17724 = tmp17725


} else {
tmp17726 := Call(__e, PrimFunc(symshen_4in_1_6), let__17428)


let__17429 := tmp17726
_ = let__17429

tmp17727 := Call(__e, PrimFunc(symshen_4autocomplete), let__17426)


tmp17728 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp17727, Nil)
}
__typedArg0 := tmp17727
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17729 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17426, tmp17728)
}
__typedArg0 := let__17426
__typedArg1 := tmp17728
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17730 := Call(__e, PrimFunc(symshen_4comb), let__17429, tmp17729)


ifres17724 = tmp17730


}

ifres17719 = ifres17724


}

let__17424 := ifres17719
_ = let__17424

tmp17734 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17424)


if True == tmp17734 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17424)
return
}


} else {
__e.Return(let__17415)
return
}


}, 1)

tmp17737 := Call(__e, ns2_1set, symshen_4_5c_1rule_6, tmp17697)


_ = tmp17737

tmp17738 := MakeNative(func(__e *ControlFlow) {
V192 := __e.Get(1)
_ = V192
tmp17767 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17759 Obj

if True == tmp17767 {
tmp17765 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17766 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp17765)
}
__typedArg0 := Nil
__typedArg1 := tmp17765
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres17761 Obj

if True == tmp17766 {
tmp17763 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp17764 := Call(__e, PrimFunc(symshen_4non_1terminal_2), tmp17763)


var ifres17762 Obj

if True == tmp17764 {
ifres17762 = True


} else {
ifres17762 = False


}

ifres17761 = ifres17762


} else {
ifres17761 = False


}

var ifres17760 Obj

if True == ifres17761 {
ifres17760 = True


} else {
ifres17760 = False


}

ifres17759 = ifres17760


} else {
ifres17759 = False


}

if True == ifres17759 {
__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symhd), __typedArg0)
})())
return
} else {
tmp17757 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17753 Obj

if True == tmp17757 {
tmp17755 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp17756 := Call(__e, PrimFunc(symshen_4non_1terminal_2), tmp17755)


var ifres17754 Obj

if True == tmp17756 {
ifres17754 = True


} else {
ifres17754 = False


}

ifres17753 = ifres17754


} else {
ifres17753 = False


}

if True == ifres17753 {
tmp17739 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp17740 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17741 := Call(__e, PrimFunc(symshen_4autocomplete), tmp17740)


tmp17742 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp17741, Nil)
}
__typedArg0 := tmp17741
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17743 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp17739, tmp17742)
}
__typedArg0 := tmp17739
__typedArg1 := tmp17742
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symappend, tmp17743)
}
__typedArg0 := symappend
__typedArg1 := tmp17743
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


} else {
tmp17751 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

if True == tmp17751 {
tmp17744 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp17745 := Call(__e, PrimFunc(symshen_4autocomplete), tmp17744)


tmp17746 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V192)
}
__typedArg0 := V192
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17747 := Call(__e, PrimFunc(symshen_4autocomplete), tmp17746)


tmp17748 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp17747, Nil)
}
__typedArg0 := tmp17747
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17749 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp17745, tmp17748)
}
__typedArg0 := tmp17745
__typedArg1 := tmp17748
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symcons, tmp17749)
}
__typedArg0 := symcons
__typedArg1 := tmp17749
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


} else {
__e.Return(V192)
return
}


}


}


}, 1)

tmp17768 := Call(__e, ns2_1set, symshen_4autocomplete, tmp17738)


_ = tmp17768

tmp17769 := MakeNative(func(__e *ControlFlow) {
V193 := __e.Get(1)
_ = V193
tmp17775 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsymbol_2) {
return PrimIsSymbol(V193)
}
__typedArg0 := V193
return Call(__e, PrimFunc(symsymbol_2), __typedArg0)
})()

if True == tmp17775 {
tmp17771 := Call(__e, PrimFunc(symexplode), V193)


let__17430 := tmp17771
_ = let__17430

tmp17772 := MakeNative(func(__e *ControlFlow) {
Z195 := __e.Get(1)
_ = Z195
__e.TailApply(PrimFunc(symshen_4_5non_1terminal_2_6), Z195)
return
}, 1)

tmp17773 := Call(__e, PrimFunc(symcompile), tmp17772, let__17430)


if True == tmp17773 {
__e.Return(True)
return
} else {
__e.Return(False)
return
}


} else {
__e.Return(False)
return
}


}, 1)

tmp17776 := Call(__e, ns2_1set, symshen_4non_1terminal_2, tmp17769)


_ = tmp17776

tmp17777 := MakeNative(func(__e *ControlFlow) {
V196 := __e.Get(1)
_ = V196
tmp17778 := Call(__e, PrimFunc(symshen_4_5packagenames_6), V196)


let__17432 := tmp17778
_ = let__17432

tmp17788 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17432)


var ifres17779 Obj

if True == tmp17788 {
tmp17780 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17779 = tmp17780


} else {
tmp17781 := Call(__e, PrimFunc(symshen_4in_1_6), let__17432)


let__17433 := tmp17781
_ = let__17433

tmp17782 := Call(__e, PrimFunc(symshen_4_5non_1terminal_1name_6), let__17433)


let__17434 := tmp17782
_ = let__17434

tmp17787 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17434)


var ifres17783 Obj

if True == tmp17787 {
tmp17784 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17783 = tmp17784


} else {
tmp17785 := Call(__e, PrimFunc(symshen_4in_1_6), let__17434)


let__17435 := tmp17785
_ = let__17435

tmp17786 := Call(__e, PrimFunc(symshen_4comb), let__17435, True)


ifres17783 = tmp17786


}

ifres17779 = ifres17783


}

let__17431 := ifres17779
_ = let__17431

tmp17806 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17431)


if True == tmp17806 {
tmp17789 := Call(__e, PrimFunc(symshen_4_5non_1terminal_1name_6), V196)


let__17437 := tmp17789
_ = let__17437

tmp17794 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17437)


var ifres17790 Obj

if True == tmp17794 {
tmp17791 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17790 = tmp17791


} else {
tmp17792 := Call(__e, PrimFunc(symshen_4in_1_6), let__17437)


let__17438 := tmp17792
_ = let__17438

tmp17793 := Call(__e, PrimFunc(symshen_4comb), let__17438, True)


ifres17790 = tmp17793


}

let__17436 := ifres17790
_ = let__17436

tmp17804 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17436)


if True == tmp17804 {
tmp17795 := Call(__e, PrimFunc(sym_5_b_6), V196)


let__17440 := tmp17795
_ = let__17440

tmp17800 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17440)


var ifres17796 Obj

if True == tmp17800 {
tmp17797 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17796 = tmp17797


} else {
tmp17798 := Call(__e, PrimFunc(symshen_4in_1_6), let__17440)


let__17441 := tmp17798
_ = let__17441

tmp17799 := Call(__e, PrimFunc(symshen_4comb), let__17441, False)


ifres17796 = tmp17799


}

let__17439 := ifres17796
_ = let__17439

tmp17802 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17439)


if True == tmp17802 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17439)
return
}


} else {
__e.Return(let__17436)
return
}


} else {
__e.Return(let__17431)
return
}


}, 1)

tmp17807 := Call(__e, ns2_1set, symshen_4_5non_1terminal_2_6, tmp17777)


_ = tmp17807

tmp17808 := MakeNative(func(__e *ControlFlow) {
V208 := __e.Get(1)
_ = V208
tmp17809 := Call(__e, PrimFunc(symshen_4_5packagename_6), V208)


let__17443 := tmp17809
_ = let__17443

tmp17823 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17443)


var ifres17810 Obj

if True == tmp17823 {
tmp17811 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17810 = tmp17811


} else {
tmp17812 := Call(__e, PrimFunc(symshen_4in_1_6), let__17443)


let__17444 := tmp17812
_ = let__17444

tmp17822 := Call(__e, PrimFunc(symshen_4hds_a_2), let__17444, MakeString("."))


var ifres17813 Obj

if True == tmp17822 {
tmp17814 := Call(__e, PrimFunc(symtail), let__17444)


let__17445 := tmp17814
_ = let__17445

tmp17815 := Call(__e, PrimFunc(symshen_4_5packagenames_6), let__17445)


let__17446 := tmp17815
_ = let__17446

tmp17820 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17446)


var ifres17816 Obj

if True == tmp17820 {
tmp17817 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17816 = tmp17817


} else {
tmp17818 := Call(__e, PrimFunc(symshen_4in_1_6), let__17446)


let__17447 := tmp17818
_ = let__17447

tmp17819 := Call(__e, PrimFunc(symshen_4comb), let__17447, symshen_4skip)


ifres17816 = tmp17819


}

ifres17813 = ifres17816


} else {
tmp17821 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17813 = tmp17821


}

ifres17810 = ifres17813


}

let__17442 := ifres17810
_ = let__17442

tmp17837 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17442)


if True == tmp17837 {
tmp17824 := Call(__e, PrimFunc(symshen_4_5packagename_6), V208)


let__17449 := tmp17824
_ = let__17449

tmp17833 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17449)


var ifres17825 Obj

if True == tmp17833 {
tmp17826 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17825 = tmp17826


} else {
tmp17827 := Call(__e, PrimFunc(symshen_4in_1_6), let__17449)


let__17450 := tmp17827
_ = let__17450

tmp17832 := Call(__e, PrimFunc(symshen_4hds_a_2), let__17450, MakeString("."))


var ifres17828 Obj

if True == tmp17832 {
tmp17829 := Call(__e, PrimFunc(symtail), let__17450)


let__17451 := tmp17829
_ = let__17451

tmp17830 := Call(__e, PrimFunc(symshen_4comb), let__17451, symshen_4skip)


ifres17828 = tmp17830


} else {
tmp17831 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17828 = tmp17831


}

ifres17825 = ifres17828


}

let__17448 := ifres17825
_ = let__17448

tmp17835 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17448)


if True == tmp17835 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17448)
return
}


} else {
__e.Return(let__17442)
return
}


}, 1)

tmp17838 := Call(__e, ns2_1set, symshen_4_5packagenames_6, tmp17808)


_ = tmp17838

tmp17839 := MakeNative(func(__e *ControlFlow) {
V219 := __e.Get(1)
_ = V219
tmp17840 := Call(__e, PrimFunc(symshen_4_5packagechar_6), V219)


let__17453 := tmp17840
_ = let__17453

tmp17850 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17453)


var ifres17841 Obj

if True == tmp17850 {
tmp17842 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17841 = tmp17842


} else {
tmp17843 := Call(__e, PrimFunc(symshen_4in_1_6), let__17453)


let__17454 := tmp17843
_ = let__17454

tmp17844 := Call(__e, PrimFunc(symshen_4_5packagename_6), let__17454)


let__17455 := tmp17844
_ = let__17455

tmp17849 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17455)


var ifres17845 Obj

if True == tmp17849 {
tmp17846 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17845 = tmp17846


} else {
tmp17847 := Call(__e, PrimFunc(symshen_4in_1_6), let__17455)


let__17456 := tmp17847
_ = let__17456

tmp17848 := Call(__e, PrimFunc(symshen_4comb), let__17456, symshen_4skip)


ifres17845 = tmp17848


}

ifres17841 = ifres17845


}

let__17452 := ifres17841
_ = let__17452

tmp17860 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17452)


if True == tmp17860 {
tmp17851 := Call(__e, PrimFunc(sym_5e_6), V219)


let__17458 := tmp17851
_ = let__17458

tmp17856 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17458)


var ifres17852 Obj

if True == tmp17856 {
tmp17853 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17852 = tmp17853


} else {
tmp17854 := Call(__e, PrimFunc(symshen_4in_1_6), let__17458)


let__17459 := tmp17854
_ = let__17459

tmp17855 := Call(__e, PrimFunc(symshen_4comb), let__17459, symshen_4skip)


ifres17852 = tmp17855


}

let__17457 := ifres17852
_ = let__17457

tmp17858 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17457)


if True == tmp17858 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17457)
return
}


} else {
__e.Return(let__17452)
return
}


}, 1)

tmp17861 := Call(__e, ns2_1set, symshen_4_5packagename_6, tmp17839)


_ = tmp17861

tmp17862 := MakeNative(func(__e *ControlFlow) {
V228 := __e.Get(1)
_ = V228
tmp17872 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V228)
}
__typedArg0 := V228
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17863 Obj

if True == tmp17872 {
tmp17864 := Call(__e, PrimFunc(symhead), V228)


let__17461 := tmp17864
_ = let__17461

tmp17865 := Call(__e, PrimFunc(symtail), V228)


let__17462 := tmp17865
_ = let__17462

tmp17869 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(let__17461, MakeString("."))
}
__typedArg0 := let__17461
__typedArg1 := MakeString(".")
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

tmp17870 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symnot) {
__typedB0, __typedOK0 := TypedBoolean(tmp17869)
if __typedOK0 && HasCanonicalPrimitiveBinding(symnot) {
return TypedMaterializeBoolean((!__typedB0))
}}
__typedArg0 := tmp17869
return Call(__e, PrimFunc(symnot), __typedArg0)
})()

var ifres17866 Obj

if True == tmp17870 {
tmp17867 := Call(__e, PrimFunc(symshen_4comb), let__17462, symshen_4skip)


ifres17866 = tmp17867


} else {
tmp17868 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17866 = tmp17868


}

ifres17863 = ifres17866


} else {
tmp17871 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17863 = tmp17871


}

let__17460 := ifres17863
_ = let__17460

tmp17874 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17460)


if True == tmp17874 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17460)
return
}


}, 1)

tmp17875 := Call(__e, ns2_1set, symshen_4_5packagechar_6, tmp17862)


_ = tmp17875

tmp17876 := MakeNative(func(__e *ControlFlow) {
V232 := __e.Get(1)
_ = V232
tmp17895 := Call(__e, PrimFunc(symshen_4hds_a_2), V232, MakeString("<"))


var ifres17877 Obj

if True == tmp17895 {
tmp17878 := Call(__e, PrimFunc(symtail), V232)


let__17464 := tmp17878
_ = let__17464

tmp17879 := Call(__e, PrimFunc(sym_5_b_6), let__17464)


let__17465 := tmp17879
_ = let__17465

tmp17893 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17465)


var ifres17880 Obj

if True == tmp17893 {
tmp17881 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17880 = tmp17881


} else {
tmp17882 := Call(__e, PrimFunc(symshen_4_5_1out), let__17465)


let__17466 := tmp17882
_ = let__17466

tmp17883 := Call(__e, PrimFunc(symshen_4in_1_6), let__17465)


let__17467 := tmp17883
_ = let__17467

tmp17887 := Call(__e, PrimFunc(symreverse), let__17466)


let__17468 := tmp17887
_ = let__17468

tmp17892 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(let__17468)
}
__typedArg0 := let__17468
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17888 Obj

if True == tmp17892 {
tmp17890 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(let__17468)
}
__typedArg0 := let__17468
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp17891 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(tmp17890, MakeString(">"))
}
__typedArg0 := tmp17890
__typedArg1 := MakeString(">")
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres17889 Obj

if True == tmp17891 {
ifres17889 = True


} else {
ifres17889 = False


}

ifres17888 = ifres17889


} else {
ifres17888 = False


}

var ifres17884 Obj

if True == ifres17888 {
tmp17885 := Call(__e, PrimFunc(symshen_4comb), let__17467, symshen_4skip)


ifres17884 = tmp17885


} else {
tmp17886 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17884 = tmp17886


}

ifres17880 = ifres17884


}

ifres17877 = ifres17880


} else {
tmp17894 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17877 = tmp17894


}

let__17463 := ifres17877
_ = let__17463

tmp17897 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17463)


if True == tmp17897 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17463)
return
}


}, 1)

tmp17898 := Call(__e, ns2_1set, symshen_4_5non_1terminal_1name_6, tmp17876)


_ = tmp17898

tmp17899 := MakeNative(func(__e *ControlFlow) {
V239 := __e.Get(1)
_ = V239
tmp17900 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symintern) {
return PrimIntern(MakeString(";"))
}
__typedArg0 := MakeString(";")
return Call(__e, PrimFunc(symintern), __typedArg0)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(V239, tmp17900)
}
__typedArg0 := V239
__typedArg1 := tmp17900
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})())
return


}, 1)

tmp17901 := Call(__e, ns2_1set, symshen_4semicolon_2, tmp17899)


_ = tmp17901

tmp17902 := MakeNative(func(__e *ControlFlow) {
V240 := __e.Get(1)
_ = V240
tmp17911 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V240)
}
__typedArg0 := V240
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17903 Obj

if True == tmp17911 {
tmp17904 := Call(__e, PrimFunc(symhead), V240)


let__17470 := tmp17904
_ = let__17470

tmp17905 := Call(__e, PrimFunc(symtail), V240)


let__17471 := tmp17905
_ = let__17471

tmp17909 := Call(__e, PrimFunc(symshen_4colon_1equal_2), let__17470)


var ifres17906 Obj

if True == tmp17909 {
tmp17907 := Call(__e, PrimFunc(symshen_4comb), let__17471, symshen_4skip)


ifres17906 = tmp17907


} else {
tmp17908 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17906 = tmp17908


}

ifres17903 = ifres17906


} else {
tmp17910 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17903 = tmp17910


}

let__17469 := ifres17903
_ = let__17469

tmp17913 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17469)


if True == tmp17913 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17469)
return
}


}, 1)

tmp17914 := Call(__e, ns2_1set, symshen_4_5colon_1equal_6, tmp17902)


_ = tmp17914

tmp17915 := MakeNative(func(__e *ControlFlow) {
V244 := __e.Get(1)
_ = V244
tmp17916 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symintern) {
return PrimIntern(MakeString(":="))
}
__typedArg0 := MakeString(":=")
return Call(__e, PrimFunc(symintern), __typedArg0)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(tmp17916, V244)
}
__typedArg0 := tmp17916
__typedArg1 := V244
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})())
return


}, 1)

tmp17917 := Call(__e, ns2_1set, symshen_4colon_1equal_2, tmp17915)


_ = tmp17917

tmp17918 := MakeNative(func(__e *ControlFlow) {
V245 := __e.Get(1)
_ = V245
tmp17919 := Call(__e, PrimFunc(symshen_4_5syntax_1item_6), V245)


let__17473 := tmp17919
_ = let__17473

tmp17932 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17473)


var ifres17920 Obj

if True == tmp17932 {
tmp17921 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17920 = tmp17921


} else {
tmp17922 := Call(__e, PrimFunc(symshen_4_5_1out), let__17473)


let__17474 := tmp17922
_ = let__17474

tmp17923 := Call(__e, PrimFunc(symshen_4in_1_6), let__17473)


let__17475 := tmp17923
_ = let__17475

tmp17924 := Call(__e, PrimFunc(symshen_4_5syntax_6), let__17475)


let__17476 := tmp17924
_ = let__17476

tmp17931 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17476)


var ifres17925 Obj

if True == tmp17931 {
tmp17926 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17925 = tmp17926


} else {
tmp17927 := Call(__e, PrimFunc(symshen_4_5_1out), let__17476)


let__17477 := tmp17927
_ = let__17477

tmp17928 := Call(__e, PrimFunc(symshen_4in_1_6), let__17476)


let__17478 := tmp17928
_ = let__17478

tmp17929 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17474, let__17477)
}
__typedArg0 := let__17474
__typedArg1 := let__17477
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17930 := Call(__e, PrimFunc(symshen_4comb), let__17478, tmp17929)


ifres17925 = tmp17930


}

ifres17920 = ifres17925


}

let__17472 := ifres17920
_ = let__17472

tmp17944 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17472)


if True == tmp17944 {
tmp17933 := Call(__e, PrimFunc(symshen_4_5syntax_1item_6), V245)


let__17480 := tmp17933
_ = let__17480

tmp17940 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17480)


var ifres17934 Obj

if True == tmp17940 {
tmp17935 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17934 = tmp17935


} else {
tmp17936 := Call(__e, PrimFunc(symshen_4_5_1out), let__17480)


let__17481 := tmp17936
_ = let__17481

tmp17937 := Call(__e, PrimFunc(symshen_4in_1_6), let__17480)


let__17482 := tmp17937
_ = let__17482

tmp17938 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17481, Nil)
}
__typedArg0 := let__17481
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp17939 := Call(__e, PrimFunc(symshen_4comb), let__17482, tmp17938)


ifres17934 = tmp17939


}

let__17479 := ifres17934
_ = let__17479

tmp17942 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17479)


if True == tmp17942 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17479)
return
}


} else {
__e.Return(let__17472)
return
}


}, 1)

tmp17945 := Call(__e, ns2_1set, symshen_4_5syntax_6, tmp17918)


_ = tmp17945

tmp17946 := MakeNative(func(__e *ControlFlow) {
V257 := __e.Get(1)
_ = V257
tmp17955 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V257)
}
__typedArg0 := V257
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17947 Obj

if True == tmp17955 {
tmp17948 := Call(__e, PrimFunc(symhead), V257)


let__17484 := tmp17948
_ = let__17484

tmp17949 := Call(__e, PrimFunc(symtail), V257)


let__17485 := tmp17949
_ = let__17485

tmp17953 := Call(__e, PrimFunc(symshen_4syntax_1item_2), let__17484)


var ifres17950 Obj

if True == tmp17953 {
tmp17951 := Call(__e, PrimFunc(symshen_4comb), let__17485, let__17484)


ifres17950 = tmp17951


} else {
tmp17952 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17950 = tmp17952


}

ifres17947 = ifres17950


} else {
tmp17954 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17947 = tmp17954


}

let__17483 := ifres17947
_ = let__17483

tmp17957 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17483)


if True == tmp17957 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17483)
return
}


}, 1)

tmp17958 := Call(__e, ns2_1set, symshen_4_5syntax_1item_6, tmp17946)


_ = tmp17958

tmp17959 := MakeNative(func(__e *ControlFlow) {
V263 := __e.Get(1)
_ = V263
tmp17995 := Call(__e, PrimFunc(symshen_4colon_1equal_2), V263)


if True == tmp17995 {
__e.Return(False)
return
} else {
tmp17993 := Call(__e, PrimFunc(symshen_4semicolon_2), V263)


if True == tmp17993 {
__e.Return(False)
return
} else {
tmp17991 := Call(__e, PrimFunc(symatom_2), V263)


if True == tmp17991 {
__e.Return(True)
return
} else {
tmp17989 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V263)
}
__typedArg0 := V263
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17970 Obj

if True == tmp17989 {
tmp17987 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V263)
}
__typedArg0 := V263
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp17988 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(symcons, tmp17987)
}
__typedArg0 := symcons
__typedArg1 := tmp17987
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres17972 Obj

if True == tmp17988 {
tmp17985 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V263)
}
__typedArg0 := V263
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17986 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp17985)
}
__typedArg0 := tmp17985
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17974 Obj

if True == tmp17986 {
tmp17982 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V263)
}
__typedArg0 := V263
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17983 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp17982)
}
__typedArg0 := tmp17982
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17984 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp17983)
}
__typedArg0 := tmp17983
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres17976 Obj

if True == tmp17984 {
tmp17978 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V263)
}
__typedArg0 := V263
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17979 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp17978)
}
__typedArg0 := tmp17978
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17980 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp17979)
}
__typedArg0 := tmp17979
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17981 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp17980)
}
__typedArg0 := Nil
__typedArg1 := tmp17980
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres17977 Obj

if True == tmp17981 {
ifres17977 = True


} else {
ifres17977 = False


}

ifres17976 = ifres17977


} else {
ifres17976 = False


}

var ifres17975 Obj

if True == ifres17976 {
ifres17975 = True


} else {
ifres17975 = False


}

ifres17974 = ifres17975


} else {
ifres17974 = False


}

var ifres17973 Obj

if True == ifres17974 {
ifres17973 = True


} else {
ifres17973 = False


}

ifres17972 = ifres17973


} else {
ifres17972 = False


}

var ifres17971 Obj

if True == ifres17972 {
ifres17971 = True


} else {
ifres17971 = False


}

ifres17970 = ifres17971


} else {
ifres17970 = False


}

if True == ifres17970 {
tmp17966 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V263)
}
__typedArg0 := V263
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17967 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp17966)
}
__typedArg0 := tmp17966
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp17968 := Call(__e, PrimFunc(symshen_4syntax_1item_2), tmp17967)


if True == tmp17968 {
tmp17961 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V263)
}
__typedArg0 := V263
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17962 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp17961)
}
__typedArg0 := tmp17961
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp17963 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp17962)
}
__typedArg0 := tmp17962
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp17964 := Call(__e, PrimFunc(symshen_4syntax_1item_2), tmp17963)


if True == tmp17964 {
__e.Return(True)
return
} else {
__e.Return(False)
return
}


} else {
__e.Return(False)
return
}


} else {
__e.Return(False)
return
}


}


}


}


}, 1)

tmp17996 := Call(__e, ns2_1set, symshen_4syntax_1item_2, tmp17959)


_ = tmp17996

tmp17997 := MakeNative(func(__e *ControlFlow) {
V264 := __e.Get(1)
_ = V264
tmp17998 := Call(__e, PrimFunc(symshen_4_5colon_1equal_6), V264)


let__17487 := tmp17998
_ = let__17487

tmp18024 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17487)


var ifres17999 Obj

if True == tmp18024 {
tmp18000 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres17999 = tmp18000


} else {
tmp18001 := Call(__e, PrimFunc(symshen_4in_1_6), let__17487)


let__17488 := tmp18001
_ = let__17488

tmp18023 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(let__17488)
}
__typedArg0 := let__17488
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18002 Obj

if True == tmp18023 {
tmp18003 := Call(__e, PrimFunc(symhead), let__17488)


let__17489 := tmp18003
_ = let__17489

tmp18004 := Call(__e, PrimFunc(symtail), let__17488)


let__17490 := tmp18004
_ = let__17490

tmp18021 := Call(__e, PrimFunc(symshen_4hds_a_2), let__17490, symwhere)


var ifres18005 Obj

if True == tmp18021 {
tmp18006 := Call(__e, PrimFunc(symtail), let__17490)


let__17491 := tmp18006
_ = let__17491

tmp18019 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(let__17491)
}
__typedArg0 := let__17491
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18007 Obj

if True == tmp18019 {
tmp18008 := Call(__e, PrimFunc(symhead), let__17491)


let__17492 := tmp18008
_ = let__17492

tmp18009 := Call(__e, PrimFunc(symtail), let__17491)


let__17493 := tmp18009
_ = let__17493

tmp18016 := Call(__e, PrimFunc(symshen_4semicolon_2), let__17489)


tmp18017 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symnot) {
__typedB0, __typedOK0 := TypedBoolean(tmp18016)
if __typedOK0 && HasCanonicalPrimitiveBinding(symnot) {
return TypedMaterializeBoolean((!__typedB0))
}}
__typedArg0 := tmp18016
return Call(__e, PrimFunc(symnot), __typedArg0)
})()

var ifres18010 Obj

if True == tmp18017 {
tmp18011 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17489, Nil)
}
__typedArg0 := let__17489
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18012 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17492, tmp18011)
}
__typedArg0 := let__17492
__typedArg1 := tmp18011
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18013 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symwhere, tmp18012)
}
__typedArg0 := symwhere
__typedArg1 := tmp18012
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18014 := Call(__e, PrimFunc(symshen_4comb), let__17493, tmp18013)


ifres18010 = tmp18014


} else {
tmp18015 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres18010 = tmp18015


}

ifres18007 = ifres18010


} else {
tmp18018 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres18007 = tmp18018


}

ifres18005 = ifres18007


} else {
tmp18020 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres18005 = tmp18020


}

ifres18002 = ifres18005


} else {
tmp18022 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres18002 = tmp18022


}

ifres17999 = ifres18002


}

let__17486 := ifres17999
_ = let__17486

tmp18043 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17486)


if True == tmp18043 {
tmp18025 := Call(__e, PrimFunc(symshen_4_5colon_1equal_6), V264)


let__17495 := tmp18025
_ = let__17495

tmp18039 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17495)


var ifres18026 Obj

if True == tmp18039 {
tmp18027 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres18026 = tmp18027


} else {
tmp18028 := Call(__e, PrimFunc(symshen_4in_1_6), let__17495)


let__17496 := tmp18028
_ = let__17496

tmp18038 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(let__17496)
}
__typedArg0 := let__17496
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18029 Obj

if True == tmp18038 {
tmp18030 := Call(__e, PrimFunc(symhead), let__17496)


let__17497 := tmp18030
_ = let__17497

tmp18031 := Call(__e, PrimFunc(symtail), let__17496)


let__17498 := tmp18031
_ = let__17498

tmp18035 := Call(__e, PrimFunc(symshen_4semicolon_2), let__17497)


tmp18036 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symnot) {
__typedB0, __typedOK0 := TypedBoolean(tmp18035)
if __typedOK0 && HasCanonicalPrimitiveBinding(symnot) {
return TypedMaterializeBoolean((!__typedB0))
}}
__typedArg0 := tmp18035
return Call(__e, PrimFunc(symnot), __typedArg0)
})()

var ifres18032 Obj

if True == tmp18036 {
tmp18033 := Call(__e, PrimFunc(symshen_4comb), let__17498, let__17497)


ifres18032 = tmp18033


} else {
tmp18034 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres18032 = tmp18034


}

ifres18029 = ifres18032


} else {
tmp18037 := Call(__e, PrimFunc(symshen_4parse_1failure))


ifres18029 = tmp18037


}

ifres18026 = ifres18029


}

let__17494 := ifres18026
_ = let__17494

tmp18041 := Call(__e, PrimFunc(symshen_4parse_1failure_2), let__17494)


if True == tmp18041 {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
} else {
__e.Return(let__17494)
return
}


} else {
__e.Return(let__17486)
return
}


}, 1)

tmp18044 := Call(__e, ns2_1set, symshen_4_5semantics_6, tmp17997)


_ = tmp18044

tmp18045 := MakeNative(func(__e *ControlFlow) {
V286 := __e.Get(1)
_ = V286
V287 := __e.Get(2)
_ = V287
V288 := __e.Get(3)
_ = V288
tmp18053 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, V288)
}
__typedArg0 := Nil
__typedArg1 := V288
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp18053 {
__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4parse_1failure, Nil)
}
__typedArg0 := symshen_4parse_1failure
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return
} else {
tmp18051 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V288)
}
__typedArg0 := V288
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

if True == tmp18051 {
tmp18046 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V288)
}
__typedArg0 := V288
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18047 := Call(__e, PrimFunc(symshen_4c_1rule_1_6shen), V286, tmp18046, V287)


tmp18048 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V288)
}
__typedArg0 := V288
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18049 := Call(__e, PrimFunc(symshen_4c_1rules_1_6shen), V286, V287, tmp18048)


__e.TailApply(PrimFunc(symshen_4combine_1c_1code), tmp18047, tmp18049)
return


} else {
__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(MakeString("implementation error in shen.c-rules->shen\n"))
}
__typedArg0 := MakeString("implementation error in shen.c-rules->shen\n")
return Call(__e, PrimFunc(symsimple_1error), __typedArg0)
})())
return
}


}


}, 3)

tmp18054 := Call(__e, ns2_1set, symshen_4c_1rules_1_6shen, tmp18045)


_ = tmp18054

tmp18055 := MakeNative(func(__e *ControlFlow) {
__e.TailApply(PrimFunc(symfail))
return
}, 0)

tmp18056 := Call(__e, ns2_1set, symshen_4parse_1failure, tmp18055)


_ = tmp18056

tmp18057 := MakeNative(func(__e *ControlFlow) {
V289 := __e.Get(1)
_ = V289
V290 := __e.Get(2)
_ = V290
tmp18058 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symResult, Nil)
}
__typedArg0 := symResult
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18059 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4parse_1failure_2, tmp18058)
}
__typedArg0 := symshen_4parse_1failure_2
__typedArg1 := tmp18058
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18060 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symResult, Nil)
}
__typedArg0 := symResult
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18061 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V290, tmp18060)
}
__typedArg0 := V290
__typedArg1 := tmp18060
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18062 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18059, tmp18061)
}
__typedArg0 := tmp18059
__typedArg1 := tmp18061
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18063 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symif, tmp18062)
}
__typedArg0 := symif
__typedArg1 := tmp18062
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18064 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18063, Nil)
}
__typedArg0 := tmp18063
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18065 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V289, tmp18064)
}
__typedArg0 := V289
__typedArg1 := tmp18064
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18066 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symResult, tmp18065)
}
__typedArg0 := symResult
__typedArg1 := tmp18065
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlet, tmp18066)
}
__typedArg0 := symlet
__typedArg1 := tmp18066
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 2)

tmp18067 := Call(__e, ns2_1set, symshen_4combine_1c_1code, tmp18057)


_ = tmp18067

tmp18068 := MakeNative(func(__e *ControlFlow) {
V297 := __e.Get(1)
_ = V297
V298 := __e.Get(2)
_ = V298
V299 := __e.Get(3)
_ = V299
tmp18082 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V298)
}
__typedArg0 := V298
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18073 Obj

if True == tmp18082 {
tmp18080 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V298)
}
__typedArg0 := V298
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18081 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18080)
}
__typedArg0 := tmp18080
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18075 Obj

if True == tmp18081 {
tmp18077 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V298)
}
__typedArg0 := V298
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18078 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18077)
}
__typedArg0 := tmp18077
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18079 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18078)
}
__typedArg0 := Nil
__typedArg1 := tmp18078
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18076 Obj

if True == tmp18079 {
ifres18076 = True


} else {
ifres18076 = False


}

ifres18075 = ifres18076


} else {
ifres18075 = False


}

var ifres18074 Obj

if True == ifres18075 {
ifres18074 = True


} else {
ifres18074 = False


}

ifres18073 = ifres18074


} else {
ifres18073 = False


}

if True == ifres18073 {
tmp18069 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V298)
}
__typedArg0 := V298
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18070 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V298)
}
__typedArg0 := V298
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18071 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18070)
}
__typedArg0 := tmp18070
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

__e.TailApply(PrimFunc(symshen_4yacc_1syntax), V297, V299, tmp18069, tmp18071)
return


} else {
__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(MakeString("implementation error in shen.c-rule->shen\n"))
}
__typedArg0 := MakeString("implementation error in shen.c-rule->shen\n")
return Call(__e, PrimFunc(symsimple_1error), __typedArg0)
})())
return
}


}, 3)

tmp18083 := Call(__e, ns2_1set, symshen_4c_1rule_1_6shen, tmp18068)


_ = tmp18083

tmp18084 := MakeNative(func(__e *ControlFlow) {
V308 := __e.Get(1)
_ = V308
V309 := __e.Get(2)
_ = V309
V310 := __e.Get(3)
_ = V310
V311 := __e.Get(4)
_ = V311
tmp18148 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, V310)
}
__typedArg0 := Nil
__typedArg1 := V310
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18126 Obj

if True == tmp18148 {
tmp18147 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V311)
}
__typedArg0 := V311
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18128 Obj

if True == tmp18147 {
tmp18145 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V311)
}
__typedArg0 := V311
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18146 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(symwhere, tmp18145)
}
__typedArg0 := symwhere
__typedArg1 := tmp18145
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18130 Obj

if True == tmp18146 {
tmp18143 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V311)
}
__typedArg0 := V311
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18144 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18143)
}
__typedArg0 := tmp18143
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18132 Obj

if True == tmp18144 {
tmp18140 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V311)
}
__typedArg0 := V311
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18141 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18140)
}
__typedArg0 := tmp18140
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18142 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18141)
}
__typedArg0 := tmp18141
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18134 Obj

if True == tmp18142 {
tmp18136 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V311)
}
__typedArg0 := V311
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18137 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18136)
}
__typedArg0 := tmp18136
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18138 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18137)
}
__typedArg0 := tmp18137
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18139 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18138)
}
__typedArg0 := Nil
__typedArg1 := tmp18138
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18135 Obj

if True == tmp18139 {
ifres18135 = True


} else {
ifres18135 = False


}

ifres18134 = ifres18135


} else {
ifres18134 = False


}

var ifres18133 Obj

if True == ifres18134 {
ifres18133 = True


} else {
ifres18133 = False


}

ifres18132 = ifres18133


} else {
ifres18132 = False


}

var ifres18131 Obj

if True == ifres18132 {
ifres18131 = True


} else {
ifres18131 = False


}

ifres18130 = ifres18131


} else {
ifres18130 = False


}

var ifres18129 Obj

if True == ifres18130 {
ifres18129 = True


} else {
ifres18129 = False


}

ifres18128 = ifres18129


} else {
ifres18128 = False


}

var ifres18127 Obj

if True == ifres18128 {
ifres18127 = True


} else {
ifres18127 = False


}

ifres18126 = ifres18127


} else {
ifres18126 = False


}

if True == ifres18126 {
tmp18085 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V311)
}
__typedArg0 := V311
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18086 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18085)
}
__typedArg0 := tmp18085
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18087 := Call(__e, PrimFunc(symshen_4process_1yacc_1semantics), tmp18086)


tmp18088 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V311)
}
__typedArg0 := V311
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18089 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18088)
}
__typedArg0 := tmp18088
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18090 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18089)
}
__typedArg0 := tmp18089
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18091 := Call(__e, PrimFunc(symshen_4yacc_1syntax), V308, V309, Nil, tmp18090)


tmp18092 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4parse_1failure, Nil)
}
__typedArg0 := symshen_4parse_1failure
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18093 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18092, Nil)
}
__typedArg0 := tmp18092
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18094 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18091, tmp18093)
}
__typedArg0 := tmp18091
__typedArg1 := tmp18093
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18095 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18087, tmp18094)
}
__typedArg0 := tmp18087
__typedArg1 := tmp18094
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symif, tmp18095)
}
__typedArg0 := symif
__typedArg1 := tmp18095
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


} else {
tmp18124 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, V310)
}
__typedArg0 := Nil
__typedArg1 := V310
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp18124 {
__e.TailApply(PrimFunc(symshen_4yacc_1semantics), V308, V309, V311)
return
} else {
tmp18122 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

if True == tmp18122 {
tmp18119 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18120 := Call(__e, PrimFunc(symshen_4non_1terminal_2), tmp18119)


if True == tmp18120 {
tmp18096 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18097 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.TailApply(PrimFunc(symshen_4non_1terminalcode), V308, V309, tmp18096, tmp18097, V311)
return


} else {
tmp18116 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18117 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symvariable_2) {
return PrimIsVariable(tmp18116)
}
__typedArg0 := tmp18116
return Call(__e, PrimFunc(symvariable_2), __typedArg0)
})()

if True == tmp18117 {
tmp18098 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18099 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.TailApply(PrimFunc(symshen_4variablecode), V308, V309, tmp18098, tmp18099, V311)
return


} else {
tmp18113 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18114 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(sym__, tmp18113)
}
__typedArg0 := sym__
__typedArg1 := tmp18113
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp18114 {
tmp18100 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18101 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.TailApply(PrimFunc(symshen_4wildcardcode), V308, V309, tmp18100, tmp18101, V311)
return


} else {
tmp18110 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18111 := Call(__e, PrimFunc(symatom_2), tmp18110)


if True == tmp18111 {
tmp18102 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18103 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.TailApply(PrimFunc(symshen_4terminalcode), V308, V309, tmp18102, tmp18103, V311)
return


} else {
tmp18107 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18108 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18107)
}
__typedArg0 := tmp18107
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

if True == tmp18108 {
tmp18104 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18105 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V310)
}
__typedArg0 := V310
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.TailApply(PrimFunc(symshen_4conscode), V308, V309, tmp18104, tmp18105, V311)
return


} else {
__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(MakeString("implementation error in shen.yacc-syntax\n"))
}
__typedArg0 := MakeString("implementation error in shen.yacc-syntax\n")
return Call(__e, PrimFunc(symsimple_1error), __typedArg0)
})())
return
}


}


}


}


}


} else {
__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(MakeString("implementation error in shen.yacc-syntax\n"))
}
__typedArg0 := MakeString("implementation error in shen.yacc-syntax\n")
return Call(__e, PrimFunc(symsimple_1error), __typedArg0)
})())
return
}


}


}


}, 4)

tmp18149 := Call(__e, ns2_1set, symshen_4yacc_1syntax, tmp18084)


_ = tmp18149

tmp18150 := MakeNative(func(__e *ControlFlow) {
V312 := __e.Get(1)
_ = V312
V313 := __e.Get(2)
_ = V313
V314 := __e.Get(3)
_ = V314
V315 := __e.Get(4)
_ = V315
V316 := __e.Get(5)
_ = V316
tmp18151 := Call(__e, PrimFunc(symconcat), symParse, V314)


let__17499 := tmp18151
_ = let__17499

tmp18152 := Call(__e, PrimFunc(symconcat), symAction, V314)


let__17500 := tmp18152
_ = let__17500

tmp18153 := Call(__e, PrimFunc(symconcat), symRemainder, V314)


let__17501 := tmp18153
_ = let__17501

tmp18154 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V313, Nil)
}
__typedArg0 := V313
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18155 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V314, tmp18154)
}
__typedArg0 := V314
__typedArg1 := tmp18154
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18156 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17499, Nil)
}
__typedArg0 := let__17499
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18157 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4parse_1failure_2, tmp18156)
}
__typedArg0 := symshen_4parse_1failure_2
__typedArg1 := tmp18156
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18158 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4parse_1failure, Nil)
}
__typedArg0 := symshen_4parse_1failure
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18159 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17499, Nil)
}
__typedArg0 := let__17499
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18160 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4in_1_6, tmp18159)
}
__typedArg0 := symshen_4in_1_6
__typedArg1 := tmp18159
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18161 := Call(__e, PrimFunc(symshen_4yacc_1syntax), V312, let__17501, V315, V316)


tmp18162 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18161, Nil)
}
__typedArg0 := tmp18161
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18163 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18160, tmp18162)
}
__typedArg0 := tmp18160
__typedArg1 := tmp18162
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18164 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17501, tmp18163)
}
__typedArg0 := let__17501
__typedArg1 := tmp18163
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18165 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlet, tmp18164)
}
__typedArg0 := symlet
__typedArg1 := tmp18164
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

let__17502 := tmp18165
_ = let__17502

tmp18176 := Call(__e, PrimFunc(symshen_4occurs_1check_2), V314, V316)


var ifres18173 Obj

if True == tmp18176 {
ifres18173 = True


} else {
tmp18175 := Call(__e, PrimFunc(symshen_4occurs_1check_2), let__17500, V316)


var ifres18174 Obj

if True == tmp18175 {
ifres18174 = True


} else {
ifres18174 = False


}

ifres18173 = ifres18174


}

var ifres18166 Obj

if True == ifres18173 {
tmp18167 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17499, Nil)
}
__typedArg0 := let__17499
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18168 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4_5_1out, tmp18167)
}
__typedArg0 := symshen_4_5_1out
__typedArg1 := tmp18167
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18169 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17502, Nil)
}
__typedArg0 := let__17502
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18170 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18168, tmp18169)
}
__typedArg0 := tmp18168
__typedArg1 := tmp18169
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18171 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17500, tmp18170)
}
__typedArg0 := let__17500
__typedArg1 := tmp18170
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18172 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlet, tmp18171)
}
__typedArg0 := symlet
__typedArg1 := tmp18171
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

ifres18166 = tmp18172


} else {
ifres18166 = let__17502


}

tmp18177 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(ifres18166, Nil)
}
__typedArg0 := ifres18166
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18178 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18158, tmp18177)
}
__typedArg0 := tmp18158
__typedArg1 := tmp18177
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18179 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18157, tmp18178)
}
__typedArg0 := tmp18157
__typedArg1 := tmp18178
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18180 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symif, tmp18179)
}
__typedArg0 := symif
__typedArg1 := tmp18179
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18181 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18180, Nil)
}
__typedArg0 := tmp18180
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18182 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18155, tmp18181)
}
__typedArg0 := tmp18155
__typedArg1 := tmp18181
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18183 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17499, tmp18182)
}
__typedArg0 := let__17499
__typedArg1 := tmp18182
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlet, tmp18183)
}
__typedArg0 := symlet
__typedArg1 := tmp18183
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 5)

tmp18184 := Call(__e, ns2_1set, symshen_4non_1terminalcode, tmp18150)


_ = tmp18184

tmp18185 := MakeNative(func(__e *ControlFlow) {
V321 := __e.Get(1)
_ = V321
V322 := __e.Get(2)
_ = V322
V323 := __e.Get(3)
_ = V323
V324 := __e.Get(4)
_ = V324
V325 := __e.Get(5)
_ = V325
tmp18186 := Call(__e, PrimFunc(symgensym), symRemainder)


let__17503 := tmp18186
_ = let__17503

tmp18187 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V322, Nil)
}
__typedArg0 := V322
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18188 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symcons_2, tmp18187)
}
__typedArg0 := symcons_2
__typedArg1 := tmp18187
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18189 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V322, Nil)
}
__typedArg0 := V322
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18190 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symtail, tmp18189)
}
__typedArg0 := symtail
__typedArg1 := tmp18189
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18191 := Call(__e, PrimFunc(symshen_4yacc_1syntax), V321, let__17503, V324, V325)


tmp18192 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18191, Nil)
}
__typedArg0 := tmp18191
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18193 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18190, tmp18192)
}
__typedArg0 := tmp18190
__typedArg1 := tmp18192
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18194 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17503, tmp18193)
}
__typedArg0 := let__17503
__typedArg1 := tmp18193
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18195 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlet, tmp18194)
}
__typedArg0 := symlet
__typedArg1 := tmp18194
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

let__17504 := tmp18195
_ = let__17504

tmp18203 := Call(__e, PrimFunc(symshen_4occurs_1check_2), V323, V325)


var ifres18196 Obj

if True == tmp18203 {
tmp18197 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V322, Nil)
}
__typedArg0 := V322
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18198 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symhead, tmp18197)
}
__typedArg0 := symhead
__typedArg1 := tmp18197
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18199 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17504, Nil)
}
__typedArg0 := let__17504
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18200 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18198, tmp18199)
}
__typedArg0 := tmp18198
__typedArg1 := tmp18199
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18201 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V323, tmp18200)
}
__typedArg0 := V323
__typedArg1 := tmp18200
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18202 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlet, tmp18201)
}
__typedArg0 := symlet
__typedArg1 := tmp18201
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

ifres18196 = tmp18202


} else {
ifres18196 = let__17504


}

tmp18204 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4parse_1failure, Nil)
}
__typedArg0 := symshen_4parse_1failure
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18205 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18204, Nil)
}
__typedArg0 := tmp18204
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18206 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(ifres18196, tmp18205)
}
__typedArg0 := ifres18196
__typedArg1 := tmp18205
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18207 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18188, tmp18206)
}
__typedArg0 := tmp18188
__typedArg1 := tmp18206
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symif, tmp18207)
}
__typedArg0 := symif
__typedArg1 := tmp18207
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 5)

tmp18208 := Call(__e, ns2_1set, symshen_4variablecode, tmp18185)


_ = tmp18208

tmp18209 := MakeNative(func(__e *ControlFlow) {
V328 := __e.Get(1)
_ = V328
V329 := __e.Get(2)
_ = V329
V330 := __e.Get(3)
_ = V330
V331 := __e.Get(4)
_ = V331
V332 := __e.Get(5)
_ = V332
tmp18210 := Call(__e, PrimFunc(symgensym), symRemainder)


let__17505 := tmp18210
_ = let__17505

tmp18211 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V329, Nil)
}
__typedArg0 := V329
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18212 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symcons_2, tmp18211)
}
__typedArg0 := symcons_2
__typedArg1 := tmp18211
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18213 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V329, Nil)
}
__typedArg0 := V329
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18214 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symtail, tmp18213)
}
__typedArg0 := symtail
__typedArg1 := tmp18213
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18215 := Call(__e, PrimFunc(symshen_4yacc_1syntax), V328, let__17505, V331, V332)


tmp18216 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18215, Nil)
}
__typedArg0 := tmp18215
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18217 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18214, tmp18216)
}
__typedArg0 := tmp18214
__typedArg1 := tmp18216
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18218 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17505, tmp18217)
}
__typedArg0 := let__17505
__typedArg1 := tmp18217
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18219 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlet, tmp18218)
}
__typedArg0 := symlet
__typedArg1 := tmp18218
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18220 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4parse_1failure, Nil)
}
__typedArg0 := symshen_4parse_1failure
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18221 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18220, Nil)
}
__typedArg0 := tmp18220
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18222 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18219, tmp18221)
}
__typedArg0 := tmp18219
__typedArg1 := tmp18221
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18223 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18212, tmp18222)
}
__typedArg0 := tmp18212
__typedArg1 := tmp18222
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symif, tmp18223)
}
__typedArg0 := symif
__typedArg1 := tmp18223
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 5)

tmp18224 := Call(__e, ns2_1set, symshen_4wildcardcode, tmp18209)


_ = tmp18224

tmp18225 := MakeNative(func(__e *ControlFlow) {
V334 := __e.Get(1)
_ = V334
V335 := __e.Get(2)
_ = V335
V336 := __e.Get(3)
_ = V336
V337 := __e.Get(4)
_ = V337
V338 := __e.Get(5)
_ = V338
tmp18226 := Call(__e, PrimFunc(symgensym), symRemainder)


let__17506 := tmp18226
_ = let__17506

tmp18227 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V336, Nil)
}
__typedArg0 := V336
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18228 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V335, tmp18227)
}
__typedArg0 := V335
__typedArg1 := tmp18227
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18229 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4hds_a_2, tmp18228)
}
__typedArg0 := symshen_4hds_a_2
__typedArg1 := tmp18228
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18230 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V335, Nil)
}
__typedArg0 := V335
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18231 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symtail, tmp18230)
}
__typedArg0 := symtail
__typedArg1 := tmp18230
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18232 := Call(__e, PrimFunc(symshen_4yacc_1syntax), V334, let__17506, V337, V338)


tmp18233 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18232, Nil)
}
__typedArg0 := tmp18232
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18234 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18231, tmp18233)
}
__typedArg0 := tmp18231
__typedArg1 := tmp18233
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18235 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17506, tmp18234)
}
__typedArg0 := let__17506
__typedArg1 := tmp18234
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18236 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlet, tmp18235)
}
__typedArg0 := symlet
__typedArg1 := tmp18235
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18237 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4parse_1failure, Nil)
}
__typedArg0 := symshen_4parse_1failure
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18238 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18237, Nil)
}
__typedArg0 := tmp18237
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18239 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18236, tmp18238)
}
__typedArg0 := tmp18236
__typedArg1 := tmp18238
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18240 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18229, tmp18239)
}
__typedArg0 := tmp18229
__typedArg1 := tmp18239
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symif, tmp18240)
}
__typedArg0 := symif
__typedArg1 := tmp18240
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 5)

tmp18241 := Call(__e, ns2_1set, symshen_4terminalcode, tmp18225)


_ = tmp18241

tmp18242 := MakeNative(func(__e *ControlFlow) {
V347 := __e.Get(1)
_ = V347
V348 := __e.Get(2)
_ = V348
tmp18248 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V347)
}
__typedArg0 := V347
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18244 Obj

if True == tmp18248 {
tmp18246 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V347)
}
__typedArg0 := V347
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18247 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(tmp18246, V348)
}
__typedArg0 := tmp18246
__typedArg1 := V348
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18245 Obj

if True == tmp18247 {
ifres18245 = True


} else {
ifres18245 = False


}

ifres18244 = ifres18245


} else {
ifres18244 = False


}

if True == ifres18244 {
__e.Return(True)
return
} else {
__e.Return(False)
return
}


}, 2)

tmp18249 := Call(__e, ns2_1set, symshen_4hds_a_2, tmp18242)


_ = tmp18249

tmp18250 := MakeNative(func(__e *ControlFlow) {
V349 := __e.Get(1)
_ = V349
V350 := __e.Get(2)
_ = V350
V351 := __e.Get(3)
_ = V351
V352 := __e.Get(4)
_ = V352
V353 := __e.Get(5)
_ = V353
tmp18251 := Call(__e, PrimFunc(symgensym), symRemainder)


let__17507 := tmp18251
_ = let__17507

tmp18252 := Call(__e, PrimFunc(symgensym), symHd)


let__17508 := tmp18252
_ = let__17508

tmp18253 := Call(__e, PrimFunc(symgensym), symTl)


let__17509 := tmp18253
_ = let__17509

tmp18254 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V350, Nil)
}
__typedArg0 := V350
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18255 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4ccons_2, tmp18254)
}
__typedArg0 := symshen_4ccons_2
__typedArg1 := tmp18254
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18256 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V350, Nil)
}
__typedArg0 := V350
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18257 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symhead, tmp18256)
}
__typedArg0 := symhead
__typedArg1 := tmp18256
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18258 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V350, Nil)
}
__typedArg0 := V350
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18259 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symtail, tmp18258)
}
__typedArg0 := symtail
__typedArg1 := tmp18258
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18260 := Call(__e, PrimFunc(symshen_4decons), V351)


tmp18261 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(sym_5end_6, Nil)
}
__typedArg0 := sym_5end_6
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18262 := Call(__e, PrimFunc(symappend), tmp18260, tmp18261)


tmp18263 := Call(__e, PrimFunc(symshen_4yacc_1syntax), V349, let__17509, V352, V353)


tmp18264 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18263, Nil)
}
__typedArg0 := tmp18263
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18265 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4processed, tmp18264)
}
__typedArg0 := symshen_4processed
__typedArg1 := tmp18264
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18266 := Call(__e, PrimFunc(symshen_4yacc_1syntax), V349, let__17508, tmp18262, tmp18265)


tmp18267 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18266, Nil)
}
__typedArg0 := tmp18266
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18268 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18259, tmp18267)
}
__typedArg0 := tmp18259
__typedArg1 := tmp18267
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18269 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17509, tmp18268)
}
__typedArg0 := let__17509
__typedArg1 := tmp18268
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18270 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18257, tmp18269)
}
__typedArg0 := tmp18257
__typedArg1 := tmp18269
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18271 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17508, tmp18270)
}
__typedArg0 := let__17508
__typedArg1 := tmp18270
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18272 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlet, tmp18271)
}
__typedArg0 := symlet
__typedArg1 := tmp18271
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18273 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4parse_1failure, Nil)
}
__typedArg0 := symshen_4parse_1failure
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18274 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18273, Nil)
}
__typedArg0 := tmp18273
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18275 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18272, tmp18274)
}
__typedArg0 := tmp18272
__typedArg1 := tmp18274
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18276 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18255, tmp18275)
}
__typedArg0 := tmp18255
__typedArg1 := tmp18275
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symif, tmp18276)
}
__typedArg0 := symif
__typedArg1 := tmp18276
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 5)

tmp18277 := Call(__e, ns2_1set, symshen_4conscode, tmp18250)


_ = tmp18277

tmp18278 := MakeNative(func(__e *ControlFlow) {
V367 := __e.Get(1)
_ = V367
tmp18290 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V367)
}
__typedArg0 := V367
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18286 Obj

if True == tmp18290 {
tmp18288 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V367)
}
__typedArg0 := V367
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18289 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18288)
}
__typedArg0 := tmp18288
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18287 Obj

if True == tmp18289 {
ifres18287 = True


} else {
ifres18287 = False


}

ifres18286 = ifres18287


} else {
ifres18286 = False


}

if True == ifres18286 {
__e.Return(True)
return
} else {
tmp18284 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V367)
}
__typedArg0 := V367
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18280 Obj

if True == tmp18284 {
tmp18282 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V367)
}
__typedArg0 := V367
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18283 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18282)
}
__typedArg0 := Nil
__typedArg1 := tmp18282
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18281 Obj

if True == tmp18283 {
ifres18281 = True


} else {
ifres18281 = False


}

ifres18280 = ifres18281


} else {
ifres18280 = False


}

if True == ifres18280 {
__e.Return(True)
return
} else {
__e.Return(False)
return
}


}


}, 1)

tmp18291 := Call(__e, ns2_1set, symshen_4ccons_2, tmp18278)


_ = tmp18291

tmp18292 := MakeNative(func(__e *ControlFlow) {
V368 := __e.Get(1)
_ = V368
tmp18319 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V368)
}
__typedArg0 := V368
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18300 Obj

if True == tmp18319 {
tmp18317 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V368)
}
__typedArg0 := V368
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18318 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(symcons, tmp18317)
}
__typedArg0 := symcons
__typedArg1 := tmp18317
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18302 Obj

if True == tmp18318 {
tmp18315 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V368)
}
__typedArg0 := V368
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18316 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18315)
}
__typedArg0 := tmp18315
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18304 Obj

if True == tmp18316 {
tmp18312 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V368)
}
__typedArg0 := V368
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18313 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18312)
}
__typedArg0 := tmp18312
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18314 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18313)
}
__typedArg0 := tmp18313
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18306 Obj

if True == tmp18314 {
tmp18308 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V368)
}
__typedArg0 := V368
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18309 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18308)
}
__typedArg0 := tmp18308
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18310 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18309)
}
__typedArg0 := tmp18309
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18311 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18310)
}
__typedArg0 := Nil
__typedArg1 := tmp18310
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18307 Obj

if True == tmp18311 {
ifres18307 = True


} else {
ifres18307 = False


}

ifres18306 = ifres18307


} else {
ifres18306 = False


}

var ifres18305 Obj

if True == ifres18306 {
ifres18305 = True


} else {
ifres18305 = False


}

ifres18304 = ifres18305


} else {
ifres18304 = False


}

var ifres18303 Obj

if True == ifres18304 {
ifres18303 = True


} else {
ifres18303 = False


}

ifres18302 = ifres18303


} else {
ifres18302 = False


}

var ifres18301 Obj

if True == ifres18302 {
ifres18301 = True


} else {
ifres18301 = False


}

ifres18300 = ifres18301


} else {
ifres18300 = False


}

if True == ifres18300 {
tmp18293 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V368)
}
__typedArg0 := V368
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18294 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18293)
}
__typedArg0 := tmp18293
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18295 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V368)
}
__typedArg0 := V368
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18296 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18295)
}
__typedArg0 := tmp18295
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18297 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18296)
}
__typedArg0 := tmp18296
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18298 := Call(__e, PrimFunc(symshen_4decons), tmp18297)


__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18294, tmp18298)
}
__typedArg0 := tmp18294
__typedArg1 := tmp18298
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


} else {
__e.Return(V368)
return
}


}, 1)

tmp18320 := Call(__e, ns2_1set, symshen_4decons, tmp18292)


_ = tmp18320

tmp18321 := MakeNative(func(__e *ControlFlow) {
V369 := __e.Get(1)
_ = V369
V370 := __e.Get(2)
_ = V370
tmp18322 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V370, Nil)
}
__typedArg0 := V370
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V369, tmp18322)
}
__typedArg0 := V369
__typedArg1 := tmp18322
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 2)

tmp18323 := Call(__e, ns2_1set, symshen_4comb, tmp18321)


_ = tmp18323

tmp18324 := MakeNative(func(__e *ControlFlow) {
V375 := __e.Get(1)
_ = V375
V376 := __e.Get(2)
_ = V376
V377 := __e.Get(3)
_ = V377
tmp18344 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V377)
}
__typedArg0 := V377
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18331 Obj

if True == tmp18344 {
tmp18342 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V377)
}
__typedArg0 := V377
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18343 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(symshen_4processed, tmp18342)
}
__typedArg0 := symshen_4processed
__typedArg1 := tmp18342
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18333 Obj

if True == tmp18343 {
tmp18340 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V377)
}
__typedArg0 := V377
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18341 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18340)
}
__typedArg0 := tmp18340
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18335 Obj

if True == tmp18341 {
tmp18337 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V377)
}
__typedArg0 := V377
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18338 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18337)
}
__typedArg0 := tmp18337
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18339 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18338)
}
__typedArg0 := Nil
__typedArg1 := tmp18338
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18336 Obj

if True == tmp18339 {
ifres18336 = True


} else {
ifres18336 = False


}

ifres18335 = ifres18336


} else {
ifres18335 = False


}

var ifres18334 Obj

if True == ifres18335 {
ifres18334 = True


} else {
ifres18334 = False


}

ifres18333 = ifres18334


} else {
ifres18333 = False


}

var ifres18332 Obj

if True == ifres18333 {
ifres18332 = True


} else {
ifres18332 = False


}

ifres18331 = ifres18332


} else {
ifres18331 = False


}

if True == ifres18331 {
tmp18325 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V377)
}
__typedArg0 := V377
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18325)
}
__typedArg0 := tmp18325
return Call(__e, PrimFunc(symhd), __typedArg0)
})())
return


} else {
tmp18326 := Call(__e, PrimFunc(symshen_4process_1yacc_1semantics), V377)


let__17510 := tmp18326
_ = let__17510

tmp18327 := Call(__e, PrimFunc(symshen_4use_1type_1info), V375, let__17510)


let__17511 := tmp18327
_ = let__17511

tmp18328 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__17511, Nil)
}
__typedArg0 := let__17511
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18329 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V376, tmp18328)
}
__typedArg0 := V376
__typedArg1 := tmp18328
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symshen_4comb, tmp18329)
}
__typedArg0 := symshen_4comb
__typedArg1 := tmp18329
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}


}, 3)

tmp18345 := Call(__e, ns2_1set, symshen_4yacc_1semantics, tmp18324)


_ = tmp18345

tmp18346 := MakeNative(func(__e *ControlFlow) {
V383 := __e.Get(1)
_ = V383
V384 := __e.Get(2)
_ = V384
tmp18534 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18355 Obj

if True == tmp18534 {
tmp18532 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18533 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(sym_i, tmp18532)
}
__typedArg0 := sym_i
__typedArg1 := tmp18532
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18357 Obj

if True == tmp18533 {
tmp18530 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18531 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18530)
}
__typedArg0 := tmp18530
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18359 Obj

if True == tmp18531 {
tmp18527 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18528 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18527)
}
__typedArg0 := tmp18527
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18529 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18528)
}
__typedArg0 := tmp18528
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18361 Obj

if True == tmp18529 {
tmp18523 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18524 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18523)
}
__typedArg0 := tmp18523
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18525 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18524)
}
__typedArg0 := tmp18524
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18526 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(symlist, tmp18525)
}
__typedArg0 := symlist
__typedArg1 := tmp18525
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18363 Obj

if True == tmp18526 {
tmp18519 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18520 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18519)
}
__typedArg0 := tmp18519
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18521 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18520)
}
__typedArg0 := tmp18520
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18522 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18521)
}
__typedArg0 := tmp18521
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18365 Obj

if True == tmp18522 {
tmp18514 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18515 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18514)
}
__typedArg0 := tmp18514
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18516 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18515)
}
__typedArg0 := tmp18515
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18517 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18516)
}
__typedArg0 := tmp18516
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18518 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18517)
}
__typedArg0 := Nil
__typedArg1 := tmp18517
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18367 Obj

if True == tmp18518 {
tmp18511 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18512 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18511)
}
__typedArg0 := tmp18511
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18513 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18512)
}
__typedArg0 := tmp18512
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18369 Obj

if True == tmp18513 {
tmp18507 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18508 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18507)
}
__typedArg0 := tmp18507
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18509 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18508)
}
__typedArg0 := tmp18508
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18510 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(sym_1_1_6, tmp18509)
}
__typedArg0 := sym_1_1_6
__typedArg1 := tmp18509
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18371 Obj

if True == tmp18510 {
tmp18503 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18504 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18503)
}
__typedArg0 := tmp18503
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18505 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18504)
}
__typedArg0 := tmp18504
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18506 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18505)
}
__typedArg0 := tmp18505
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18373 Obj

if True == tmp18506 {
tmp18498 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18499 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18498)
}
__typedArg0 := tmp18498
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18500 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18499)
}
__typedArg0 := tmp18499
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18501 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18500)
}
__typedArg0 := tmp18500
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18502 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18501)
}
__typedArg0 := tmp18501
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18375 Obj

if True == tmp18502 {
tmp18492 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18493 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18492)
}
__typedArg0 := tmp18492
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18494 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18493)
}
__typedArg0 := tmp18493
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18495 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18494)
}
__typedArg0 := tmp18494
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18496 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18495)
}
__typedArg0 := tmp18495
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18497 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(symstr, tmp18496)
}
__typedArg0 := symstr
__typedArg1 := tmp18496
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18377 Obj

if True == tmp18497 {
tmp18486 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18487 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18486)
}
__typedArg0 := tmp18486
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18488 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18487)
}
__typedArg0 := tmp18487
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18489 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18488)
}
__typedArg0 := tmp18488
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18490 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18489)
}
__typedArg0 := tmp18489
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18491 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18490)
}
__typedArg0 := tmp18490
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18379 Obj

if True == tmp18491 {
tmp18479 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18480 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18479)
}
__typedArg0 := tmp18479
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18481 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18480)
}
__typedArg0 := tmp18480
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18482 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18481)
}
__typedArg0 := tmp18481
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18483 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18482)
}
__typedArg0 := tmp18482
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18484 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18483)
}
__typedArg0 := tmp18483
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18485 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18484)
}
__typedArg0 := tmp18484
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18381 Obj

if True == tmp18485 {
tmp18471 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18472 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18471)
}
__typedArg0 := tmp18471
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18473 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18472)
}
__typedArg0 := tmp18472
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18474 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18473)
}
__typedArg0 := tmp18473
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18475 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18474)
}
__typedArg0 := tmp18474
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18476 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18475)
}
__typedArg0 := tmp18475
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18477 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18476)
}
__typedArg0 := tmp18476
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18478 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(symlist, tmp18477)
}
__typedArg0 := symlist
__typedArg1 := tmp18477
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18383 Obj

if True == tmp18478 {
tmp18463 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18464 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18463)
}
__typedArg0 := tmp18463
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18465 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18464)
}
__typedArg0 := tmp18464
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18466 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18465)
}
__typedArg0 := tmp18465
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18467 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18466)
}
__typedArg0 := tmp18466
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18468 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18467)
}
__typedArg0 := tmp18467
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18469 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18468)
}
__typedArg0 := tmp18468
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18470 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18469)
}
__typedArg0 := tmp18469
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18385 Obj

if True == tmp18470 {
tmp18454 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18455 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18454)
}
__typedArg0 := tmp18454
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18456 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18455)
}
__typedArg0 := tmp18455
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18457 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18456)
}
__typedArg0 := tmp18456
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18458 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18457)
}
__typedArg0 := tmp18457
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18459 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18458)
}
__typedArg0 := tmp18458
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18460 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18459)
}
__typedArg0 := tmp18459
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18461 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18460)
}
__typedArg0 := tmp18460
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18462 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18461)
}
__typedArg0 := Nil
__typedArg1 := tmp18461
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18387 Obj

if True == tmp18462 {
tmp18447 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18448 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18447)
}
__typedArg0 := tmp18447
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18449 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18448)
}
__typedArg0 := tmp18448
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18450 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18449)
}
__typedArg0 := tmp18449
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18451 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18450)
}
__typedArg0 := tmp18450
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18452 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18451)
}
__typedArg0 := tmp18451
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18453 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18452)
}
__typedArg0 := tmp18452
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18389 Obj

if True == tmp18453 {
tmp18439 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18440 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18439)
}
__typedArg0 := tmp18439
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18441 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18440)
}
__typedArg0 := tmp18440
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18442 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18441)
}
__typedArg0 := tmp18441
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18443 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18442)
}
__typedArg0 := tmp18442
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18444 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18443)
}
__typedArg0 := tmp18443
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18445 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18444)
}
__typedArg0 := tmp18444
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18446 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18445)
}
__typedArg0 := Nil
__typedArg1 := tmp18445
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18391 Obj

if True == tmp18446 {
tmp18434 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18435 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18434)
}
__typedArg0 := tmp18434
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18436 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18435)
}
__typedArg0 := tmp18435
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18437 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18436)
}
__typedArg0 := tmp18436
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18438 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18437)
}
__typedArg0 := tmp18437
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18393 Obj

if True == tmp18438 {
tmp18428 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18429 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18428)
}
__typedArg0 := tmp18428
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18430 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18429)
}
__typedArg0 := tmp18429
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18431 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18430)
}
__typedArg0 := tmp18430
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18432 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18431)
}
__typedArg0 := tmp18431
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18433 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(sym_j, tmp18432)
}
__typedArg0 := sym_j
__typedArg1 := tmp18432
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18395 Obj

if True == tmp18433 {
tmp18422 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18423 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18422)
}
__typedArg0 := tmp18422
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18424 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18423)
}
__typedArg0 := tmp18423
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18425 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18424)
}
__typedArg0 := tmp18424
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18426 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18425)
}
__typedArg0 := tmp18425
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18427 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18426)
}
__typedArg0 := Nil
__typedArg1 := tmp18426
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18397 Obj

if True == tmp18427 {
tmp18409 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18410 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18409)
}
__typedArg0 := tmp18409
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18411 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18410)
}
__typedArg0 := tmp18410
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18412 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18411)
}
__typedArg0 := tmp18411
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18413 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18414 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18413)
}
__typedArg0 := tmp18413
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18415 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18414)
}
__typedArg0 := tmp18414
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18416 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18415)
}
__typedArg0 := tmp18415
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18417 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18416)
}
__typedArg0 := tmp18416
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18418 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18417)
}
__typedArg0 := tmp18417
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18419 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18418)
}
__typedArg0 := tmp18418
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18420 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18419)
}
__typedArg0 := tmp18419
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18421 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(tmp18412, tmp18420)
}
__typedArg0 := tmp18412
__typedArg1 := tmp18420
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18399 Obj

if True == tmp18421 {
tmp18401 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18402 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18401)
}
__typedArg0 := tmp18401
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18403 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18402)
}
__typedArg0 := tmp18402
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18404 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18403)
}
__typedArg0 := tmp18403
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18405 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18404)
}
__typedArg0 := tmp18404
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18406 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18405)
}
__typedArg0 := tmp18405
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18407 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18406)
}
__typedArg0 := tmp18406
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18408 := Call(__e, PrimFunc(symshen_4monomorphic_2), tmp18407)


var ifres18400 Obj

if True == tmp18408 {
ifres18400 = True


} else {
ifres18400 = False


}

ifres18399 = ifres18400


} else {
ifres18399 = False


}

var ifres18398 Obj

if True == ifres18399 {
ifres18398 = True


} else {
ifres18398 = False


}

ifres18397 = ifres18398


} else {
ifres18397 = False


}

var ifres18396 Obj

if True == ifres18397 {
ifres18396 = True


} else {
ifres18396 = False


}

ifres18395 = ifres18396


} else {
ifres18395 = False


}

var ifres18394 Obj

if True == ifres18395 {
ifres18394 = True


} else {
ifres18394 = False


}

ifres18393 = ifres18394


} else {
ifres18393 = False


}

var ifres18392 Obj

if True == ifres18393 {
ifres18392 = True


} else {
ifres18392 = False


}

ifres18391 = ifres18392


} else {
ifres18391 = False


}

var ifres18390 Obj

if True == ifres18391 {
ifres18390 = True


} else {
ifres18390 = False


}

ifres18389 = ifres18390


} else {
ifres18389 = False


}

var ifres18388 Obj

if True == ifres18389 {
ifres18388 = True


} else {
ifres18388 = False


}

ifres18387 = ifres18388


} else {
ifres18387 = False


}

var ifres18386 Obj

if True == ifres18387 {
ifres18386 = True


} else {
ifres18386 = False


}

ifres18385 = ifres18386


} else {
ifres18385 = False


}

var ifres18384 Obj

if True == ifres18385 {
ifres18384 = True


} else {
ifres18384 = False


}

ifres18383 = ifres18384


} else {
ifres18383 = False


}

var ifres18382 Obj

if True == ifres18383 {
ifres18382 = True


} else {
ifres18382 = False


}

ifres18381 = ifres18382


} else {
ifres18381 = False


}

var ifres18380 Obj

if True == ifres18381 {
ifres18380 = True


} else {
ifres18380 = False


}

ifres18379 = ifres18380


} else {
ifres18379 = False


}

var ifres18378 Obj

if True == ifres18379 {
ifres18378 = True


} else {
ifres18378 = False


}

ifres18377 = ifres18378


} else {
ifres18377 = False


}

var ifres18376 Obj

if True == ifres18377 {
ifres18376 = True


} else {
ifres18376 = False


}

ifres18375 = ifres18376


} else {
ifres18375 = False


}

var ifres18374 Obj

if True == ifres18375 {
ifres18374 = True


} else {
ifres18374 = False


}

ifres18373 = ifres18374


} else {
ifres18373 = False


}

var ifres18372 Obj

if True == ifres18373 {
ifres18372 = True


} else {
ifres18372 = False


}

ifres18371 = ifres18372


} else {
ifres18371 = False


}

var ifres18370 Obj

if True == ifres18371 {
ifres18370 = True


} else {
ifres18370 = False


}

ifres18369 = ifres18370


} else {
ifres18369 = False


}

var ifres18368 Obj

if True == ifres18369 {
ifres18368 = True


} else {
ifres18368 = False


}

ifres18367 = ifres18368


} else {
ifres18367 = False


}

var ifres18366 Obj

if True == ifres18367 {
ifres18366 = True


} else {
ifres18366 = False


}

ifres18365 = ifres18366


} else {
ifres18365 = False


}

var ifres18364 Obj

if True == ifres18365 {
ifres18364 = True


} else {
ifres18364 = False


}

ifres18363 = ifres18364


} else {
ifres18363 = False


}

var ifres18362 Obj

if True == ifres18363 {
ifres18362 = True


} else {
ifres18362 = False


}

ifres18361 = ifres18362


} else {
ifres18361 = False


}

var ifres18360 Obj

if True == ifres18361 {
ifres18360 = True


} else {
ifres18360 = False


}

ifres18359 = ifres18360


} else {
ifres18359 = False


}

var ifres18358 Obj

if True == ifres18359 {
ifres18358 = True


} else {
ifres18358 = False


}

ifres18357 = ifres18358


} else {
ifres18357 = False


}

var ifres18356 Obj

if True == ifres18357 {
ifres18356 = True


} else {
ifres18356 = False


}

ifres18355 = ifres18356


} else {
ifres18355 = False


}

if True == ifres18355 {
tmp18347 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V383)
}
__typedArg0 := V383
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18348 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18347)
}
__typedArg0 := tmp18347
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18349 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18348)
}
__typedArg0 := tmp18348
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18350 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18349)
}
__typedArg0 := tmp18349
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18351 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18350)
}
__typedArg0 := tmp18350
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18352 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18351)
}
__typedArg0 := tmp18351
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18353 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V384, tmp18352)
}
__typedArg0 := V384
__typedArg1 := tmp18352
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symtype, tmp18353)
}
__typedArg0 := symtype
__typedArg1 := tmp18353
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


} else {
__e.Return(V384)
return
}


}, 2)

tmp18535 := Call(__e, ns2_1set, symshen_4use_1type_1info, tmp18346)


_ = tmp18535

tmp18536 := MakeNative(func(__e *ControlFlow) {
V387 := __e.Get(1)
_ = V387
tmp18546 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symvariable_2) {
return PrimIsVariable(V387)
}
__typedArg0 := V387
return Call(__e, PrimFunc(symvariable_2), __typedArg0)
})()

if True == tmp18546 {
__e.Return(False)
return
} else {
tmp18544 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V387)
}
__typedArg0 := V387
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

if True == tmp18544 {
tmp18541 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V387)
}
__typedArg0 := V387
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18542 := Call(__e, PrimFunc(symshen_4monomorphic_2), tmp18541)


if True == tmp18542 {
tmp18538 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V387)
}
__typedArg0 := V387
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18539 := Call(__e, PrimFunc(symshen_4monomorphic_2), tmp18538)


if True == tmp18539 {
__e.Return(True)
return
} else {
__e.Return(False)
return
}


} else {
__e.Return(False)
return
}


} else {
__e.Return(True)
return
}


}


}, 1)

tmp18547 := Call(__e, ns2_1set, symshen_4monomorphic_2, tmp18536)


_ = tmp18547

tmp18548 := MakeNative(func(__e *ControlFlow) {
V388 := __e.Get(1)
_ = V388
tmp18574 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V388)
}
__typedArg0 := V388
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18556 Obj

if True == tmp18574 {
tmp18572 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V388)
}
__typedArg0 := V388
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18573 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(symprotect, tmp18572)
}
__typedArg0 := symprotect
__typedArg1 := tmp18572
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18558 Obj

if True == tmp18573 {
tmp18570 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V388)
}
__typedArg0 := V388
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18571 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18570)
}
__typedArg0 := tmp18570
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18560 Obj

if True == tmp18571 {
tmp18567 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V388)
}
__typedArg0 := V388
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18568 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18567)
}
__typedArg0 := tmp18567
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18569 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18568)
}
__typedArg0 := Nil
__typedArg1 := tmp18568
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18562 Obj

if True == tmp18569 {
tmp18564 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V388)
}
__typedArg0 := V388
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18565 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18564)
}
__typedArg0 := tmp18564
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18566 := Call(__e, PrimFunc(symshen_4non_1terminal_2), tmp18565)


var ifres18563 Obj

if True == tmp18566 {
ifres18563 = True


} else {
ifres18563 = False


}

ifres18562 = ifres18563


} else {
ifres18562 = False


}

var ifres18561 Obj

if True == ifres18562 {
ifres18561 = True


} else {
ifres18561 = False


}

ifres18560 = ifres18561


} else {
ifres18560 = False


}

var ifres18559 Obj

if True == ifres18560 {
ifres18559 = True


} else {
ifres18559 = False


}

ifres18558 = ifres18559


} else {
ifres18558 = False


}

var ifres18557 Obj

if True == ifres18558 {
ifres18557 = True


} else {
ifres18557 = False


}

ifres18556 = ifres18557


} else {
ifres18556 = False


}

if True == ifres18556 {
tmp18549 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V388)
}
__typedArg0 := V388
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18549)
}
__typedArg0 := tmp18549
return Call(__e, PrimFunc(symhd), __typedArg0)
})())
return


} else {
tmp18554 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V388)
}
__typedArg0 := V388
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

if True == tmp18554 {
tmp18550 := MakeNative(func(__e *ControlFlow) {
Z389 := __e.Get(1)
_ = Z389
__e.TailApply(PrimFunc(symshen_4process_1yacc_1semantics), Z389)
return
}, 1)

__e.TailApply(PrimFunc(symmap), tmp18550, V388)
return


} else {
tmp18552 := Call(__e, PrimFunc(symshen_4non_1terminal_2), V388)


if True == tmp18552 {
__e.TailApply(PrimFunc(symconcat), symAction, V388)
return
} else {
__e.Return(V388)
return
}


}


}


}, 1)

tmp18575 := Call(__e, ns2_1set, symshen_4process_1yacc_1semantics, tmp18548)


_ = tmp18575

tmp18576 := MakeNative(func(__e *ControlFlow) {
V392 := __e.Get(1)
_ = V392
tmp18589 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(V392)
}
__typedArg0 := V392
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18580 Obj

if True == tmp18589 {
tmp18587 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V392)
}
__typedArg0 := V392
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18588 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(tmp18587)
}
__typedArg0 := tmp18587
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18582 Obj

if True == tmp18588 {
tmp18584 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V392)
}
__typedArg0 := V392
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18585 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(tmp18584)
}
__typedArg0 := tmp18584
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18586 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, tmp18585)
}
__typedArg0 := Nil
__typedArg1 := tmp18585
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18583 Obj

if True == tmp18586 {
ifres18583 = True


} else {
ifres18583 = False


}

ifres18582 = ifres18583


} else {
ifres18582 = False


}

var ifres18581 Obj

if True == ifres18582 {
ifres18581 = True


} else {
ifres18581 = False


}

ifres18580 = ifres18581


} else {
ifres18580 = False


}

if True == ifres18580 {
tmp18577 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V392)
}
__typedArg0 := V392
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18577)
}
__typedArg0 := tmp18577
return Call(__e, PrimFunc(symhd), __typedArg0)
})())
return


} else {
tmp18578 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(V392)
}
__typedArg0 := V392
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(tmp18578)
}
__typedArg0 := tmp18578
return Call(__e, PrimFunc(symhd), __typedArg0)
})())
return


}


}, 1)

tmp18590 := Call(__e, ns2_1set, symshen_4_5_1out, tmp18576)


_ = tmp18590

tmp18591 := MakeNative(func(__e *ControlFlow) {
V393 := __e.Get(1)
_ = V393
__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(V393)
}
__typedArg0 := V393
return Call(__e, PrimFunc(symhd), __typedArg0)
})())
return
}, 1)

tmp18592 := Call(__e, ns2_1set, symshen_4in_1_6, tmp18591)


_ = tmp18592

tmp18593 := MakeNative(func(__e *ControlFlow) {
V394 := __e.Get(1)
_ = V394
tmp18594 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V394, Nil)
}
__typedArg0 := V394
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(Nil, tmp18594)
}
__typedArg0 := Nil
__typedArg1 := tmp18594
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 1)

tmp18595 := Call(__e, ns2_1set, sym_5_b_6, tmp18593)


_ = tmp18595

tmp18596 := MakeNative(func(__e *ControlFlow) {
V395 := __e.Get(1)
_ = V395
tmp18597 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(Nil, Nil)
}
__typedArg0 := Nil
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V395, tmp18597)
}
__typedArg0 := V395
__typedArg1 := tmp18597
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 1)

tmp18598 := Call(__e, ns2_1set, sym_5e_6, tmp18596)


_ = tmp18598

tmp18599 := MakeNative(func(__e *ControlFlow) {
V398 := __e.Get(1)
_ = V398
tmp18602 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(Nil, V398)
}
__typedArg0 := Nil
__typedArg1 := V398
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp18602 {
tmp18600 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(Nil, Nil)
}
__typedArg0 := Nil
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(Nil, tmp18600)
}
__typedArg0 := Nil
__typedArg1 := tmp18600
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


} else {
__e.TailApply(PrimFunc(symshen_4parse_1failure))
return
}


}, 1)

__e.TailApply(ns2_1set, sym_5end_6, tmp18599)
return




}, 0)

