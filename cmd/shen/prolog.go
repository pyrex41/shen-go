//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var PrologMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp9556 := MakeNative1(func(__e *ControlFlow, V1599 Obj) Obj {
return TailCall2(__e, SymFn(symshen_4assert_d), V1599, symshen_4top)
panic("unreachable")
})

tmp9557 := Call2(__e, ns2_1set, symasserta, tmp9556)


_ = tmp9557

tmp9558 := MakeNative1(func(__e *ControlFlow, V1600 Obj) Obj {
return TailCall2(__e, SymFn(symshen_4assert_d), V1600, symshen_4bottom)
panic("unreachable")
})

tmp9559 := Call2(__e, ns2_1set, symassertz, tmp9558)


_ = tmp9559

tmp9560 := MakeNative2(func(__e *ControlFlow, V1601, V1602 Obj) Obj {
tmp9585 := GConsP(__e, V1601)

var ifres9578 Obj

if True == tmp9585 {
tmp9583 := GTl(__e, V1601)

tmp9584 := GConsP(__e, tmp9583)

var ifres9579 Obj

if True == tmp9584 {
tmp9580 := GTl(__e, V1601)

tmp9581 := GHd(__e, tmp9580)

tmp9582 := GEq(__e, sym_5_1_1, tmp9581)

ifres9579 = tmp9582


} else {
ifres9579 = False


}

ifres9578 = ifres9579


} else {
ifres9578 = False


}

if True == ifres9578 {
tmp9561 := GHd(__e, V1601)

tmp9562 := Call1(__e, SymFn(symshen_4predicate), tmp9561)


let__9338 := tmp9562
_ = let__9338

tmp9563 := GHd(__e, V1601)

tmp9564 := Call1(__e, SymFn(symshen_4terms), tmp9563)


let__9339 := tmp9564
_ = let__9339

tmp9565 := Call1(__e, SymFn(symlength), let__9339)


let__9340 := tmp9565
_ = let__9340

tmp9566 := Call1(__e, SymFn(symshen_4parameters), let__9340)


let__9341 := tmp9566
_ = let__9341

tmp9567 := Call1(__e, SymFn(symarity), let__9338)


let__9342 := tmp9567
_ = let__9342

tmp9573 := GEq(__e, let__9342, MakeInteger(-1))

var ifres9568 Obj

if True == tmp9573 {
tmp9569 := Call2(__e, SymFn(symshen_4create_1skeleton), let__9338, let__9341)


tmp9570 := Call1(__e, SymFn(symeval), tmp9569)


_ = tmp9570

tmp9571 := GValue(__e, sym_dproperty_1vector_d)

tmp9572 := Call4(__e, SymFn(symput), let__9338, symshen_4dynamic, Nil, tmp9571)


ifres9568 = tmp9572


} else {
ifres9568 = symshen_4skip


}

let__9343 := ifres9568
_ = let__9343

tmp9574 := GTl(__e, V1601)

tmp9575 := GTl(__e, tmp9574)

tmp9576 := Call5(__e, SymFn(symshen_4insert_1info), let__9338, let__9339, tmp9575, V1601, V1602)


let__9344 := tmp9576
_ = let__9344

return let__9338


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4assert_d)
}


panic("unreachable")
})

tmp9586 := Call2(__e, ns2_1set, symshen_4assert_d, tmp9560)


_ = tmp9586

tmp9587 := MakeNative1(func(__e *ControlFlow, V1612 Obj) Obj {
tmp9589 := GConsP(__e, V1612)

if True == tmp9589 {
return GHd(__e, V1612)
} else {
return V1612
}


panic("unreachable")
})

tmp9590 := Call2(__e, ns2_1set, symshen_4predicate, tmp9587)


_ = tmp9590

tmp9591 := MakeNative1(func(__e *ControlFlow, V1617 Obj) Obj {
tmp9593 := GConsP(__e, V1617)

if True == tmp9593 {
return GTl(__e, V1617)
} else {
return Nil
}


panic("unreachable")
})

tmp9594 := Call2(__e, ns2_1set, symshen_4terms, tmp9591)


_ = tmp9594

tmp9595 := MakeNative2(func(__e *ControlFlow, V1618, V1619 Obj) Obj {
tmp9596 := Call2(__e, SymFn(symshen_4dynamic_1default), V1618, V1619)


tmp9597 := GCons(__e, V1618, tmp9596)

return GCons(__e, symdefprolog, tmp9597)


panic("unreachable")
})

tmp9598 := Call2(__e, ns2_1set, symshen_4create_1skeleton, tmp9595)


_ = tmp9598

tmp9599 := MakeNative2(func(__e *ControlFlow, V1620, V1621 Obj) Obj {
tmp9600 := Call1(__e, SymFn(symshen_4cons_1form), V1621)


tmp9601 := GCons(__e, symshen_4dynamic, Nil)

tmp9602 := GCons(__e, V1620, tmp9601)

tmp9603 := GCons(__e, symget, tmp9602)

tmp9604 := GCons(__e, tmp9603, Nil)

tmp9605 := GCons(__e, tmp9600, tmp9604)

tmp9606 := GCons(__e, symshen_4call_1dynamic, tmp9605)

tmp9607 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

tmp9608 := GCons(__e, tmp9607, Nil)

tmp9609 := GCons(__e, tmp9606, tmp9608)

tmp9610 := GCons(__e, sym_5_1_1, tmp9609)

return TailCall2(__e, SymFn(symappend), V1621, tmp9610)


panic("unreachable")
})

tmp9611 := Call2(__e, ns2_1set, symshen_4dynamic_1default, tmp9599)


_ = tmp9611

tmp9612 := MakeNative5(func(__e *ControlFlow, V1622, V1623, V1624, V1625, V1626 Obj) Obj {
tmp9613 := Call1(__e, SymFn(symgensym), symg)


let__9345 := tmp9613
_ = let__9345

tmp9614 := GCons(__e, let__9345, Nil)

tmp9615 := GCons(__e, symdefprolog, tmp9614)

tmp9616 := GCons(__e, sym_5_1_1, V1624)

tmp9617 := Call2(__e, SymFn(symappend), V1623, tmp9616)


tmp9618 := Call2(__e, SymFn(symappend), tmp9615, tmp9617)


tmp9619 := Call1(__e, SymFn(symeval), tmp9618)


let__9346 := tmp9619
_ = let__9346

tmp9620 := Call1(__e, SymFn(symfn), let__9345)


tmp9621 := GCons(__e, let__9345, V1625)

tmp9622 := GCons(__e, tmp9620, tmp9621)

let__9347 := tmp9622
_ = let__9347

tmp9623 := GValue(__e, sym_dproperty_1vector_d)

tmp9624 := Call3(__e, SymFn(symget), V1622, symshen_4dynamic, tmp9623)


let__9348 := tmp9624
_ = let__9348

tmp9629 := GEq(__e, V1626, symshen_4top)

var ifres9625 Obj

if True == tmp9629 {
tmp9626 := GCons(__e, let__9347, let__9348)

ifres9625 = tmp9626


} else {
tmp9627 := GCons(__e, let__9347, Nil)

tmp9628 := Call2(__e, SymFn(symappend), let__9348, tmp9627)


ifres9625 = tmp9628


}

let__9349 := ifres9625
_ = let__9349

tmp9630 := GValue(__e, sym_dproperty_1vector_d)

return TailCall4(__e, SymFn(symput), V1622, symshen_4dynamic, let__9349, tmp9630)


panic("unreachable")
})

tmp9631 := Call2(__e, ns2_1set, symshen_4insert_1info, tmp9612)


_ = tmp9631

tmp9632 := MakeNative0(func(__e *ControlFlow) Obj {
tmp9633 := GValue(__e, symshen_4_dnames_d)

let__9350 := tmp9633
_ = let__9350

tmp9639 := Call1(__e, SymFn(symempty_2), let__9350)


var ifres9634 Obj

if True == tmp9639 {
tmp9635 := Call1(__e, SymFn(symgensym), symg)


ifres9634 = tmp9635


} else {
tmp9636 := GTl(__e, let__9350)

tmp9637 := PrimGuard2(__e, symset, PrimSet, symshen_4_dnames_d, tmp9636)

_ = tmp9637

tmp9638 := GHd(__e, let__9350)

ifres9634 = tmp9638


}

let__9351 := ifres9634
_ = let__9351

return let__9351


panic("unreachable")
})

tmp9640 := Call2(__e, ns2_1set, symshen_4newname, tmp9632)


_ = tmp9640

tmp9641 := (func() Obj {
var __self Obj
__self = MakeNative6(func(__e *ControlFlow, __self1, __self2, __self3, __self4, __self5, __self6 Obj) Obj {
__selftop:
V1634 := __self1
_ = V1634
V1635 := __self2
_ = V1635
V1636 := __self3
_ = V1636
V1637 := __self4
_ = V1637
V1638 := __self5
_ = V1638
V1639 := __self6
_ = V1639
tmp9653 := Call1(__e, SymFn(symshen_4unlocked_2), V1637)


var ifres9642 Obj

if True == tmp9653 {
tmp9643 := Call2(__e, SymFn(symshen_4lazyderef), V1635, V1636)


let__9353 := tmp9643
_ = let__9353

tmp9652 := GConsP(__e, let__9353)

var ifres9644 Obj

if True == tmp9652 {
tmp9645 := GHd(__e, let__9353)

tmp9646 := Call2(__e, SymFn(symshen_4lazyderef), tmp9645, V1636)


let__9354 := tmp9646
_ = let__9354

tmp9651 := GConsP(__e, let__9354)

var ifres9647 Obj

if True == tmp9651 {
tmp9648 := GHd(__e, let__9354)

let__9355 := tmp9648
_ = let__9355

tmp9649 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp9649

tmp9650 := Call6(__e, SymFn(symshen_4callrec), let__9355, V1634, V1636, V1637, V1638, V1639)


ifres9647 = tmp9650


} else {
ifres9647 = False


}

ifres9644 = ifres9647


} else {
ifres9644 = False


}

ifres9642 = ifres9644


} else {
ifres9642 = False


}

let__9352 := ifres9642
_ = let__9352

tmp9662 := GEq(__e, let__9352, False)

if True == tmp9662 {
tmp9660 := Call1(__e, SymFn(symshen_4unlocked_2), V1637)


if True == tmp9660 {
tmp9654 := Call2(__e, SymFn(symshen_4lazyderef), V1635, V1636)


let__9356 := tmp9654
_ = let__9356

tmp9658 := GConsP(__e, let__9356)

if True == tmp9658 {
tmp9655 := GTl(__e, let__9356)

let__9357 := tmp9655
_ = let__9357

tmp9656 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp9656

if SymFn(symshen_4call_1dynamic) == __self {
__self1, __self2, __self3, __self4, __self5, __self6 = V1634, let__9357, V1636, V1637, V1638, V1639
__e.Tick()
goto __selftop
}
return TailCall6(__e, SymFn(symshen_4call_1dynamic), V1634, let__9357, V1636, V1637, V1638, V1639)


} else {
return False
}


} else {
return False
}


} else {
return let__9352
}


panic("unreachable")
})
return __self
})()

tmp9663 := Call2(__e, ns2_1set, symshen_4call_1dynamic, tmp9641)


_ = tmp9663

tmp9664 := (func() Obj {
var __self Obj
__self = MakeNative6(func(__e *ControlFlow, __self1, __self2, __self3, __self4, __self5, __self6 Obj) Obj {
__selftop:
V1646 := __self1
_ = V1646
V1647 := __self2
_ = V1647
V1648 := __self3
_ = V1648
V1649 := __self4
_ = V1649
V1650 := __self5
_ = V1650
V1651 := __self6
_ = V1651
tmp9674 := GEq(__e, Nil, V1647)

if True == tmp9674 {
tmp9665 := Call1(__e, V1646, V1648)


tmp9666 := Call1(__e, tmp9665, V1649)


tmp9667 := Call1(__e, tmp9666, V1650)


return TailCall1(__e, tmp9667, V1651)


} else {
tmp9672 := GConsP(__e, V1647)

if True == tmp9672 {
tmp9668 := GHd(__e, V1647)

tmp9669 := Call1(__e, V1646, tmp9668)


tmp9670 := GTl(__e, V1647)

if SymFn(symshen_4callrec) == __self {
__self1, __self2, __self3, __self4, __self5, __self6 = tmp9669, tmp9670, V1648, V1649, V1650, V1651
__e.Tick()
goto __selftop
}
return TailCall6(__e, SymFn(symshen_4callrec), tmp9669, tmp9670, V1648, V1649, V1650, V1651)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4callrec)
}


}


panic("unreachable")
})
return __self
})()

tmp9675 := Call2(__e, ns2_1set, symshen_4callrec, tmp9664)


_ = tmp9675

tmp9676 := MakeNative1(func(__e *ControlFlow, V1652 Obj) Obj {
tmp9691 := GConsP(__e, V1652)

var ifres9684 Obj

if True == tmp9691 {
tmp9689 := GTl(__e, V1652)

tmp9690 := GConsP(__e, tmp9689)

var ifres9685 Obj

if True == tmp9690 {
tmp9686 := GTl(__e, V1652)

tmp9687 := GHd(__e, tmp9686)

tmp9688 := GEq(__e, sym_5_1_1, tmp9687)

ifres9685 = tmp9688


} else {
ifres9685 = False


}

ifres9684 = ifres9685


} else {
ifres9684 = False


}

if True == ifres9684 {
tmp9677 := GHd(__e, V1652)

tmp9678 := Call1(__e, SymFn(symshen_4predicate), tmp9677)


let__9358 := tmp9678
_ = let__9358

tmp9679 := GValue(__e, sym_dproperty_1vector_d)

tmp9680 := Call3(__e, SymFn(symget), let__9358, symshen_4dynamic, tmp9679)


let__9359 := tmp9680
_ = let__9359

tmp9681 := Call2(__e, SymFn(symshen_4retract_1clause), V1652, let__9359)


tmp9682 := GValue(__e, sym_dproperty_1vector_d)

return TailCall4(__e, SymFn(symput), let__9358, symshen_4dynamic, tmp9681, tmp9682)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symretract)
}


panic("unreachable")
})

tmp9692 := Call2(__e, ns2_1set, symretract, tmp9676)


_ = tmp9692

tmp9693 := MakeNative2(func(__e *ControlFlow, V1660, V1661 Obj) Obj {
tmp9720 := GEq(__e, Nil, V1661)

if True == tmp9720 {
return Nil
} else {
tmp9718 := GConsP(__e, V1661)

var ifres9706 Obj

if True == tmp9718 {
tmp9716 := GHd(__e, V1661)

tmp9717 := GConsP(__e, tmp9716)

var ifres9707 Obj

if True == tmp9717 {
tmp9713 := GHd(__e, V1661)

tmp9714 := GTl(__e, tmp9713)

tmp9715 := GConsP(__e, tmp9714)

var ifres9708 Obj

if True == tmp9715 {
tmp9709 := GHd(__e, V1661)

tmp9710 := GTl(__e, tmp9709)

tmp9711 := GTl(__e, tmp9710)

tmp9712 := GEq(__e, V1660, tmp9711)

ifres9708 = tmp9712


} else {
ifres9708 = False


}

ifres9707 = ifres9708


} else {
ifres9707 = False


}

ifres9706 = ifres9707


} else {
ifres9706 = False


}

if True == ifres9706 {
tmp9694 := GHd(__e, V1661)

tmp9695 := GTl(__e, tmp9694)

tmp9696 := GHd(__e, tmp9695)

tmp9697 := GValue(__e, symshen_4_dnames_d)

tmp9698 := GCons(__e, tmp9696, tmp9697)

tmp9699 := PrimGuard2(__e, symset, PrimSet, symshen_4_dnames_d, tmp9698)

_ = tmp9699

return GTl(__e, V1661)


} else {
tmp9704 := GConsP(__e, V1661)

if True == tmp9704 {
tmp9700 := GHd(__e, V1661)

tmp9701 := GTl(__e, V1661)

tmp9702 := Call2(__e, SymFn(symshen_4retract_1clause), V1660, tmp9701)


return GCons(__e, tmp9700, tmp9702)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4retract_1clause)
}


}


}


panic("unreachable")
})

tmp9721 := Call2(__e, ns2_1set, symshen_4retract_1clause, tmp9693)


_ = tmp9721

tmp9722 := MakeNative2(func(__e *ControlFlow, V1662, V1663 Obj) Obj {
tmp9723 := MakeNative1(func(__e *ControlFlow, Z1664 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4_5defprolog_6), Z1664)
panic("unreachable")
})

tmp9724 := GCons(__e, V1662, V1663)

return TailCall2(__e, SymFn(symcompile), tmp9723, tmp9724)


panic("unreachable")
})

tmp9725 := Call2(__e, ns2_1set, symshen_4compile_1prolog, tmp9722)


_ = tmp9725

tmp9726 := MakeNative1(func(__e *ControlFlow, V1665 Obj) Obj {
tmp9742 := GConsP(__e, V1665)

var ifres9727 Obj

if True == tmp9742 {
tmp9728 := Call1(__e, SymFn(symhead), V1665)


let__9361 := tmp9728
_ = let__9361

tmp9729 := Call1(__e, SymFn(symtail), V1665)


let__9362 := tmp9729
_ = let__9362

tmp9730 := Call1(__e, SymFn(symshen_4_5clauses_6), let__9362)


let__9363 := tmp9730
_ = let__9363

tmp9740 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9363)


var ifres9731 Obj

if True == tmp9740 {
tmp9732 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9731 = tmp9732


} else {
tmp9733 := Call1(__e, SymFn(symshen_4_5_1out), let__9363)


let__9364 := tmp9733
_ = let__9364

tmp9734 := Call1(__e, SymFn(symshen_4in_1_6), let__9363)


let__9365 := tmp9734
_ = let__9365

tmp9735 := Call2(__e, SymFn(symshen_4prolog_1arity_1check), let__9361, let__9364)


let__9366 := tmp9735
_ = let__9366

tmp9736 := MakeNative1(func(__e *ControlFlow, Z1674 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4linearise_1clause), Z1674)
panic("unreachable")
})

tmp9737 := Call2(__e, SymFn(symmap), tmp9736, let__9364)


let__9367 := tmp9737
_ = let__9367

tmp9738 := Call2(__e, SymFn(symshen_4horn_1clause_1procedure), let__9361, let__9367)


tmp9739 := Call2(__e, SymFn(symshen_4comb), let__9365, tmp9738)


ifres9731 = tmp9739


}

ifres9727 = ifres9731


} else {
tmp9741 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9727 = tmp9741


}

let__9360 := ifres9727
_ = let__9360

tmp9744 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9360)


if True == tmp9744 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9360
}


panic("unreachable")
})

tmp9745 := Call2(__e, ns2_1set, symshen_4_5defprolog_6, tmp9726)


_ = tmp9745

tmp9746 := MakeNative2(func(__e *ControlFlow, V1677, V1678 Obj) Obj {
tmp9783 := GConsP(__e, V1678)

var ifres9768 Obj

if True == tmp9783 {
tmp9781 := GHd(__e, V1678)

tmp9782 := GConsP(__e, tmp9781)

var ifres9769 Obj

if True == tmp9782 {
tmp9778 := GHd(__e, V1678)

tmp9779 := GTl(__e, tmp9778)

tmp9780 := GConsP(__e, tmp9779)

var ifres9770 Obj

if True == tmp9780 {
tmp9774 := GHd(__e, V1678)

tmp9775 := GTl(__e, tmp9774)

tmp9776 := GTl(__e, tmp9775)

tmp9777 := GEq(__e, Nil, tmp9776)

var ifres9771 Obj

if True == tmp9777 {
tmp9772 := GTl(__e, V1678)

tmp9773 := GEq(__e, Nil, tmp9772)

ifres9771 = tmp9773


} else {
ifres9771 = False


}

ifres9770 = ifres9771


} else {
ifres9770 = False


}

ifres9769 = ifres9770


} else {
ifres9769 = False


}

ifres9768 = ifres9769


} else {
ifres9768 = False


}

if True == ifres9768 {
tmp9747 := GHd(__e, V1678)

tmp9748 := GHd(__e, tmp9747)

return TailCall1(__e, SymFn(symlength), tmp9748)


} else {
tmp9766 := GConsP(__e, V1678)

var ifres9754 Obj

if True == tmp9766 {
tmp9764 := GHd(__e, V1678)

tmp9765 := GConsP(__e, tmp9764)

var ifres9755 Obj

if True == tmp9765 {
tmp9761 := GHd(__e, V1678)

tmp9762 := GTl(__e, tmp9761)

tmp9763 := GConsP(__e, tmp9762)

var ifres9756 Obj

if True == tmp9763 {
tmp9757 := GHd(__e, V1678)

tmp9758 := GTl(__e, tmp9757)

tmp9759 := GTl(__e, tmp9758)

tmp9760 := GEq(__e, Nil, tmp9759)

ifres9756 = tmp9760


} else {
ifres9756 = False


}

ifres9755 = ifres9756


} else {
ifres9755 = False


}

ifres9754 = ifres9755


} else {
ifres9754 = False


}

if True == ifres9754 {
tmp9749 := GHd(__e, V1678)

tmp9750 := GHd(__e, tmp9749)

tmp9751 := Call1(__e, SymFn(symlength), tmp9750)


tmp9752 := GTl(__e, V1678)

return TailCall3(__e, SymFn(symshen_4pac_1h), V1677, tmp9751, tmp9752)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4prolog_1arity_1check)
}


}


panic("unreachable")
})

tmp9784 := Call2(__e, ns2_1set, symshen_4prolog_1arity_1check, tmp9746)


_ = tmp9784

tmp9785 := (func() Obj {
var __self Obj
__self = MakeNative3(func(__e *ControlFlow, __self1, __self2, __self3 Obj) Obj {
__selftop:
V1683 := __self1
_ = V1683
V1684 := __self2
_ = V1684
V1685 := __self3
_ = V1685
tmp9800 := GEq(__e, Nil, V1685)

if True == tmp9800 {
return V1684
} else {
tmp9798 := GConsP(__e, V1685)

var ifres9795 Obj

if True == tmp9798 {
tmp9796 := GHd(__e, V1685)

tmp9797 := GConsP(__e, tmp9796)

ifres9795 = tmp9797


} else {
ifres9795 = False


}

if True == ifres9795 {
tmp9790 := GHd(__e, V1685)

tmp9791 := GHd(__e, tmp9790)

tmp9792 := Call1(__e, SymFn(symlength), tmp9791)


tmp9793 := GEq(__e, V1684, tmp9792)

if True == tmp9793 {
tmp9786 := GTl(__e, V1685)

if SymFn(symshen_4pac_1h) == __self {
__self1, __self2, __self3 = V1683, V1684, tmp9786
__e.Tick()
goto __selftop
}
return TailCall3(__e, SymFn(symshen_4pac_1h), V1683, V1684, tmp9786)


} else {
tmp9787 := Call3(__e, SymFn(symshen_4app), V1683, MakeString("\n"), symshen_4a)


return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("arity error in prolog procedure "), tmp9787))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("arity error in prolog procedure "), tmp9787)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()


}


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4pac_1h)
}


}


panic("unreachable")
})
return __self
})()

tmp9801 := Call2(__e, ns2_1set, symshen_4pac_1h, tmp9785)


_ = tmp9801

tmp9802 := MakeNative1(func(__e *ControlFlow, V1686 Obj) Obj {
tmp9803 := Call1(__e, SymFn(symshen_4_5clause_6), V1686)


let__9369 := tmp9803
_ = let__9369

tmp9816 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9369)


var ifres9804 Obj

if True == tmp9816 {
tmp9805 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9804 = tmp9805


} else {
tmp9806 := Call1(__e, SymFn(symshen_4_5_1out), let__9369)


let__9370 := tmp9806
_ = let__9370

tmp9807 := Call1(__e, SymFn(symshen_4in_1_6), let__9369)


let__9371 := tmp9807
_ = let__9371

tmp9808 := Call1(__e, SymFn(symshen_4_5clauses_6), let__9371)


let__9372 := tmp9808
_ = let__9372

tmp9815 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9372)


var ifres9809 Obj

if True == tmp9815 {
tmp9810 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9809 = tmp9810


} else {
tmp9811 := Call1(__e, SymFn(symshen_4_5_1out), let__9372)


let__9373 := tmp9811
_ = let__9373

tmp9812 := Call1(__e, SymFn(symshen_4in_1_6), let__9372)


let__9374 := tmp9812
_ = let__9374

tmp9813 := GCons(__e, let__9370, let__9373)

tmp9814 := Call2(__e, SymFn(symshen_4comb), let__9374, tmp9813)


ifres9809 = tmp9814


}

ifres9804 = ifres9809


}

let__9368 := ifres9804
_ = let__9368

tmp9832 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9368)


if True == tmp9832 {
tmp9817 := Call1(__e, SymFn(sym_5_b_6), V1686)


let__9376 := tmp9817
_ = let__9376

tmp9828 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9376)


var ifres9818 Obj

if True == tmp9828 {
tmp9819 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9818 = tmp9819


} else {
tmp9820 := Call1(__e, SymFn(symshen_4_5_1out), let__9376)


let__9377 := tmp9820
_ = let__9377

tmp9821 := Call1(__e, SymFn(symshen_4in_1_6), let__9376)


let__9378 := tmp9821
_ = let__9378

tmp9826 := Call1(__e, SymFn(symempty_2), let__9377)


var ifres9822 Obj

if True == tmp9826 {
ifres9822 = Nil


} else {
tmp9823 := Call3(__e, SymFn(symshen_4app), let__9377, MakeString("\n ..."), symshen_4r)


tmp9825 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("Prolog syntax error here:\n "), tmp9823))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("Prolog syntax error here:\n "), tmp9823)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()

ifres9822 = tmp9825


}

tmp9827 := Call2(__e, SymFn(symshen_4comb), let__9378, ifres9822)


ifres9818 = tmp9827


}

let__9375 := ifres9818
_ = let__9375

tmp9830 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9375)


if True == tmp9830 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9375
}


} else {
return let__9368
}


panic("unreachable")
})

tmp9833 := Call2(__e, ns2_1set, symshen_4_5clauses_6, tmp9802)


_ = tmp9833

tmp9834 := MakeNative1(func(__e *ControlFlow, V1698 Obj) Obj {
tmp9848 := GConsP(__e, V1698)

var ifres9841 Obj

if True == tmp9848 {
tmp9846 := GTl(__e, V1698)

tmp9847 := GConsP(__e, tmp9846)

var ifres9842 Obj

if True == tmp9847 {
tmp9843 := GTl(__e, V1698)

tmp9844 := GTl(__e, tmp9843)

tmp9845 := GEq(__e, Nil, tmp9844)

ifres9842 = tmp9845


} else {
ifres9842 = False


}

ifres9841 = ifres9842


} else {
ifres9841 = False


}

if True == ifres9841 {
tmp9835 := GHd(__e, V1698)

tmp9836 := GTl(__e, V1698)

tmp9837 := GHd(__e, tmp9836)

tmp9838 := Call2(__e, SymFn(sym_8p), tmp9835, tmp9837)


tmp9839 := Call1(__e, SymFn(symshen_4linearise), tmp9838)


return TailCall1(__e, SymFn(symshen_4lch), tmp9839)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4linearise_1clause)
}


panic("unreachable")
})

tmp9849 := Call2(__e, ns2_1set, symshen_4linearise_1clause, tmp9834)


_ = tmp9849

tmp9850 := MakeNative1(func(__e *ControlFlow, V1699 Obj) Obj {
tmp9856 := Call1(__e, SymFn(symtuple_2), V1699)


if True == tmp9856 {
tmp9851 := Call1(__e, SymFn(symfst), V1699)


tmp9852 := Call1(__e, SymFn(symsnd), V1699)


tmp9853 := Call1(__e, SymFn(symshen_4lchh), tmp9852)


tmp9854 := GCons(__e, tmp9853, Nil)

return GCons(__e, tmp9851, tmp9854)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4lch)
}


panic("unreachable")
})

tmp9857 := Call2(__e, ns2_1set, symshen_4lch, tmp9850)


_ = tmp9857

tmp9858 := MakeNative1(func(__e *ControlFlow, V1700 Obj) Obj {
tmp9912 := GConsP(__e, V1700)

var ifres9870 Obj

if True == tmp9912 {
tmp9910 := GHd(__e, V1700)

tmp9911 := GEq(__e, symwhere, tmp9910)

var ifres9871 Obj

if True == tmp9911 {
tmp9908 := GTl(__e, V1700)

tmp9909 := GConsP(__e, tmp9908)

var ifres9872 Obj

if True == tmp9909 {
tmp9905 := GTl(__e, V1700)

tmp9906 := GHd(__e, tmp9905)

tmp9907 := GConsP(__e, tmp9906)

var ifres9873 Obj

if True == tmp9907 {
tmp9901 := GTl(__e, V1700)

tmp9902 := GHd(__e, tmp9901)

tmp9903 := GHd(__e, tmp9902)

tmp9904 := GEq(__e, sym_a, tmp9903)

var ifres9874 Obj

if True == tmp9904 {
tmp9897 := GTl(__e, V1700)

tmp9898 := GHd(__e, tmp9897)

tmp9899 := GTl(__e, tmp9898)

tmp9900 := GConsP(__e, tmp9899)

var ifres9875 Obj

if True == tmp9900 {
tmp9892 := GTl(__e, V1700)

tmp9893 := GHd(__e, tmp9892)

tmp9894 := GTl(__e, tmp9893)

tmp9895 := GTl(__e, tmp9894)

tmp9896 := GConsP(__e, tmp9895)

var ifres9876 Obj

if True == tmp9896 {
tmp9886 := GTl(__e, V1700)

tmp9887 := GHd(__e, tmp9886)

tmp9888 := GTl(__e, tmp9887)

tmp9889 := GTl(__e, tmp9888)

tmp9890 := GTl(__e, tmp9889)

tmp9891 := GEq(__e, Nil, tmp9890)

var ifres9877 Obj

if True == tmp9891 {
tmp9883 := GTl(__e, V1700)

tmp9884 := GTl(__e, tmp9883)

tmp9885 := GConsP(__e, tmp9884)

var ifres9878 Obj

if True == tmp9885 {
tmp9879 := GTl(__e, V1700)

tmp9880 := GTl(__e, tmp9879)

tmp9881 := GTl(__e, tmp9880)

tmp9882 := GEq(__e, Nil, tmp9881)

ifres9878 = tmp9882


} else {
ifres9878 = False


}

ifres9877 = ifres9878


} else {
ifres9877 = False


}

ifres9876 = ifres9877


} else {
ifres9876 = False


}

ifres9875 = ifres9876


} else {
ifres9875 = False


}

ifres9874 = ifres9875


} else {
ifres9874 = False


}

ifres9873 = ifres9874


} else {
ifres9873 = False


}

ifres9872 = ifres9873


} else {
ifres9872 = False


}

ifres9871 = ifres9872


} else {
ifres9871 = False


}

ifres9870 = ifres9871


} else {
ifres9870 = False


}

if True == ifres9870 {
tmp9860 := GValue(__e, symshen_4_doccurs_d)

var ifres9859 Obj

if True == tmp9860 {
ifres9859 = symis_b


} else {
ifres9859 = symis


}

tmp9861 := GTl(__e, V1700)

tmp9862 := GHd(__e, tmp9861)

tmp9863 := GTl(__e, tmp9862)

tmp9864 := GCons(__e, ifres9859, tmp9863)

tmp9865 := GTl(__e, V1700)

tmp9866 := GTl(__e, tmp9865)

tmp9867 := GHd(__e, tmp9866)

tmp9868 := Call1(__e, SymFn(symshen_4lchh), tmp9867)


return GCons(__e, tmp9864, tmp9868)


} else {
return V1700
}


panic("unreachable")
})

tmp9913 := Call2(__e, ns2_1set, symshen_4lchh, tmp9858)


_ = tmp9913

tmp9914 := MakeNative1(func(__e *ControlFlow, V1701 Obj) Obj {
tmp9915 := Call1(__e, SymFn(symshen_4_5head_6), V1701)


let__9380 := tmp9915
_ = let__9380

tmp9938 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9380)


var ifres9916 Obj

if True == tmp9938 {
tmp9917 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9916 = tmp9917


} else {
tmp9918 := Call1(__e, SymFn(symshen_4_5_1out), let__9380)


let__9381 := tmp9918
_ = let__9381

tmp9919 := Call1(__e, SymFn(symshen_4in_1_6), let__9380)


let__9382 := tmp9919
_ = let__9382

tmp9937 := Call2(__e, SymFn(symshen_4hds_a_2), let__9382, sym_5_1_1)


var ifres9920 Obj

if True == tmp9937 {
tmp9921 := Call1(__e, SymFn(symtail), let__9382)


let__9383 := tmp9921
_ = let__9383

tmp9922 := Call1(__e, SymFn(symshen_4_5body_6), let__9383)


let__9384 := tmp9922
_ = let__9384

tmp9935 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9384)


var ifres9923 Obj

if True == tmp9935 {
tmp9924 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9923 = tmp9924


} else {
tmp9925 := Call1(__e, SymFn(symshen_4_5_1out), let__9384)


let__9385 := tmp9925
_ = let__9385

tmp9926 := Call1(__e, SymFn(symshen_4in_1_6), let__9384)


let__9386 := tmp9926
_ = let__9386

tmp9927 := Call1(__e, SymFn(symshen_4_5sc_6), let__9386)


let__9387 := tmp9927
_ = let__9387

tmp9934 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9387)


var ifres9928 Obj

if True == tmp9934 {
tmp9929 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9928 = tmp9929


} else {
tmp9930 := Call1(__e, SymFn(symshen_4in_1_6), let__9387)


let__9388 := tmp9930
_ = let__9388

tmp9931 := GCons(__e, let__9385, Nil)

tmp9932 := GCons(__e, let__9381, tmp9931)

tmp9933 := Call2(__e, SymFn(symshen_4comb), let__9388, tmp9932)


ifres9928 = tmp9933


}

ifres9923 = ifres9928


}

ifres9920 = ifres9923


} else {
tmp9936 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9920 = tmp9936


}

ifres9916 = ifres9920


}

let__9379 := ifres9916
_ = let__9379

tmp9940 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9379)


if True == tmp9940 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9379
}


panic("unreachable")
})

tmp9941 := Call2(__e, ns2_1set, symshen_4_5clause_6, tmp9914)


_ = tmp9941

tmp9942 := MakeNative1(func(__e *ControlFlow, V1712 Obj) Obj {
tmp9943 := Call1(__e, SymFn(symshen_4_5hterm_6), V1712)


let__9390 := tmp9943
_ = let__9390

tmp9956 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9390)


var ifres9944 Obj

if True == tmp9956 {
tmp9945 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9944 = tmp9945


} else {
tmp9946 := Call1(__e, SymFn(symshen_4_5_1out), let__9390)


let__9391 := tmp9946
_ = let__9391

tmp9947 := Call1(__e, SymFn(symshen_4in_1_6), let__9390)


let__9392 := tmp9947
_ = let__9392

tmp9948 := Call1(__e, SymFn(symshen_4_5head_6), let__9392)


let__9393 := tmp9948
_ = let__9393

tmp9955 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9393)


var ifres9949 Obj

if True == tmp9955 {
tmp9950 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9949 = tmp9950


} else {
tmp9951 := Call1(__e, SymFn(symshen_4_5_1out), let__9393)


let__9394 := tmp9951
_ = let__9394

tmp9952 := Call1(__e, SymFn(symshen_4in_1_6), let__9393)


let__9395 := tmp9952
_ = let__9395

tmp9953 := GCons(__e, let__9391, let__9394)

tmp9954 := Call2(__e, SymFn(symshen_4comb), let__9395, tmp9953)


ifres9949 = tmp9954


}

ifres9944 = ifres9949


}

let__9389 := ifres9944
_ = let__9389

tmp9966 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9389)


if True == tmp9966 {
tmp9957 := Call1(__e, SymFn(sym_5e_6), V1712)


let__9397 := tmp9957
_ = let__9397

tmp9962 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9397)


var ifres9958 Obj

if True == tmp9962 {
tmp9959 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9958 = tmp9959


} else {
tmp9960 := Call1(__e, SymFn(symshen_4in_1_6), let__9397)


let__9398 := tmp9960
_ = let__9398

tmp9961 := Call2(__e, SymFn(symshen_4comb), let__9398, Nil)


ifres9958 = tmp9961


}

let__9396 := ifres9958
_ = let__9396

tmp9964 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9396)


if True == tmp9964 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9396
}


} else {
return let__9389
}


panic("unreachable")
})

tmp9967 := Call2(__e, ns2_1set, symshen_4_5head_6, tmp9942)


_ = tmp9967

tmp9968 := MakeNative1(func(__e *ControlFlow, V1723 Obj) Obj {
tmp9980 := GConsP(__e, V1723)

var ifres9969 Obj

if True == tmp9980 {
tmp9970 := Call1(__e, SymFn(symhead), V1723)


let__9400 := tmp9970
_ = let__9400

tmp9971 := Call1(__e, SymFn(symtail), V1723)


let__9401 := tmp9971
_ = let__9401

tmp9978 := Call1(__e, SymFn(symatom_2), let__9400)


var ifres9975 Obj

if True == tmp9978 {
tmp9976 := Call1(__e, SymFn(symshen_4prolog_1keyword_2), let__9400)


ifres9975 = GNot(__e, tmp9976)


} else {
ifres9975 = False


}

var ifres9972 Obj

if True == ifres9975 {
tmp9973 := Call2(__e, SymFn(symshen_4comb), let__9401, let__9400)


ifres9972 = tmp9973


} else {
tmp9974 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9972 = tmp9974


}

ifres9969 = ifres9972


} else {
tmp9979 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9969 = tmp9979


}

let__9399 := ifres9969
_ = let__9399

tmp10134 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9399)


if True == tmp10134 {
tmp9990 := GConsP(__e, V1723)

var ifres9981 Obj

if True == tmp9990 {
tmp9982 := Call1(__e, SymFn(symhead), V1723)


let__9403 := tmp9982
_ = let__9403

tmp9983 := Call1(__e, SymFn(symtail), V1723)


let__9404 := tmp9983
_ = let__9404

tmp9987 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp9988 := GEq(__e, let__9403, tmp9987)

var ifres9984 Obj

if True == tmp9988 {
tmp9985 := Call2(__e, SymFn(symshen_4comb), let__9404, let__9403)


ifres9984 = tmp9985


} else {
tmp9986 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9984 = tmp9986


}

ifres9981 = ifres9984


} else {
tmp9989 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9981 = tmp9989


}

let__9402 := ifres9981
_ = let__9402

tmp10132 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9402)


if True == tmp10132 {
tmp10020 := Call1(__e, SymFn(symshen_4ccons_2), V1723)


var ifres9991 Obj

if True == tmp10020 {
tmp9992 := Call1(__e, SymFn(symhead), V1723)


let__9406 := tmp9992
_ = let__9406

tmp9993 := Call1(__e, SymFn(symtail), V1723)


let__9407 := tmp9993
_ = let__9407

tmp10018 := Call2(__e, SymFn(symshen_4hds_a_2), let__9406, symcons)


var ifres9994 Obj

if True == tmp10018 {
tmp9995 := Call1(__e, SymFn(symtail), let__9406)


let__9408 := tmp9995
_ = let__9408

tmp9996 := Call1(__e, SymFn(symshen_4_5hterm1_6), let__9408)


let__9409 := tmp9996
_ = let__9409

tmp10016 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9409)


var ifres9997 Obj

if True == tmp10016 {
tmp9998 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9997 = tmp9998


} else {
tmp9999 := Call1(__e, SymFn(symshen_4_5_1out), let__9409)


let__9410 := tmp9999
_ = let__9410

tmp10000 := Call1(__e, SymFn(symshen_4in_1_6), let__9409)


let__9411 := tmp10000
_ = let__9411

tmp10001 := Call1(__e, SymFn(symshen_4_5hterm2_6), let__9411)


let__9412 := tmp10001
_ = let__9412

tmp10015 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9412)


var ifres10002 Obj

if True == tmp10015 {
tmp10003 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10002 = tmp10003


} else {
tmp10004 := Call1(__e, SymFn(symshen_4_5_1out), let__9412)


let__9413 := tmp10004
_ = let__9413

tmp10005 := Call1(__e, SymFn(symshen_4in_1_6), let__9412)


let__9414 := tmp10005
_ = let__9414

tmp10006 := Call1(__e, SymFn(sym_5end_6), let__9414)


let__9415 := tmp10006
_ = let__9415

tmp10014 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9415)


var ifres10007 Obj

if True == tmp10014 {
tmp10008 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10007 = tmp10008


} else {
tmp10009 := Call1(__e, SymFn(symshen_4in_1_6), let__9415)


let__9416 := tmp10009
_ = let__9416

tmp10010 := GCons(__e, let__9413, Nil)

tmp10011 := GCons(__e, let__9410, tmp10010)

tmp10012 := GCons(__e, symcons, tmp10011)

tmp10013 := Call2(__e, SymFn(symshen_4comb), let__9407, tmp10012)


ifres10007 = tmp10013


}

ifres10002 = ifres10007


}

ifres9997 = ifres10002


}

ifres9994 = ifres9997


} else {
tmp10017 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9994 = tmp10017


}

ifres9991 = ifres9994


} else {
tmp10019 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres9991 = tmp10019


}

let__9405 := ifres9991
_ = let__9405

tmp10130 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9405)


if True == tmp10130 {
tmp10043 := Call1(__e, SymFn(symshen_4ccons_2), V1723)


var ifres10021 Obj

if True == tmp10043 {
tmp10022 := Call1(__e, SymFn(symhead), V1723)


let__9418 := tmp10022
_ = let__9418

tmp10023 := Call1(__e, SymFn(symtail), V1723)


let__9419 := tmp10023
_ = let__9419

tmp10041 := Call2(__e, SymFn(symshen_4hds_a_2), let__9418, sym_7)


var ifres10024 Obj

if True == tmp10041 {
tmp10025 := Call1(__e, SymFn(symtail), let__9418)


let__9420 := tmp10025
_ = let__9420

tmp10026 := Call1(__e, SymFn(symshen_4_5hterm_6), let__9420)


let__9421 := tmp10026
_ = let__9421

tmp10039 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9421)


var ifres10027 Obj

if True == tmp10039 {
tmp10028 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10027 = tmp10028


} else {
tmp10029 := Call1(__e, SymFn(symshen_4_5_1out), let__9421)


let__9422 := tmp10029
_ = let__9422

tmp10030 := Call1(__e, SymFn(symshen_4in_1_6), let__9421)


let__9423 := tmp10030
_ = let__9423

tmp10031 := Call1(__e, SymFn(sym_5end_6), let__9423)


let__9424 := tmp10031
_ = let__9424

tmp10038 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9424)


var ifres10032 Obj

if True == tmp10038 {
tmp10033 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10032 = tmp10033


} else {
tmp10034 := Call1(__e, SymFn(symshen_4in_1_6), let__9424)


let__9425 := tmp10034
_ = let__9425

tmp10035 := GCons(__e, let__9422, Nil)

tmp10036 := GCons(__e, symshen_4_7m, tmp10035)

tmp10037 := Call2(__e, SymFn(symshen_4comb), let__9419, tmp10036)


ifres10032 = tmp10037


}

ifres10027 = ifres10032


}

ifres10024 = ifres10027


} else {
tmp10040 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10024 = tmp10040


}

ifres10021 = ifres10024


} else {
tmp10042 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10021 = tmp10042


}

let__9417 := ifres10021
_ = let__9417

tmp10128 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9417)


if True == tmp10128 {
tmp10066 := Call1(__e, SymFn(symshen_4ccons_2), V1723)


var ifres10044 Obj

if True == tmp10066 {
tmp10045 := Call1(__e, SymFn(symhead), V1723)


let__9427 := tmp10045
_ = let__9427

tmp10046 := Call1(__e, SymFn(symtail), V1723)


let__9428 := tmp10046
_ = let__9428

tmp10064 := Call2(__e, SymFn(symshen_4hds_a_2), let__9427, sym_1)


var ifres10047 Obj

if True == tmp10064 {
tmp10048 := Call1(__e, SymFn(symtail), let__9427)


let__9429 := tmp10048
_ = let__9429

tmp10049 := Call1(__e, SymFn(symshen_4_5hterm_6), let__9429)


let__9430 := tmp10049
_ = let__9430

tmp10062 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9430)


var ifres10050 Obj

if True == tmp10062 {
tmp10051 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10050 = tmp10051


} else {
tmp10052 := Call1(__e, SymFn(symshen_4_5_1out), let__9430)


let__9431 := tmp10052
_ = let__9431

tmp10053 := Call1(__e, SymFn(symshen_4in_1_6), let__9430)


let__9432 := tmp10053
_ = let__9432

tmp10054 := Call1(__e, SymFn(sym_5end_6), let__9432)


let__9433 := tmp10054
_ = let__9433

tmp10061 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9433)


var ifres10055 Obj

if True == tmp10061 {
tmp10056 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10055 = tmp10056


} else {
tmp10057 := Call1(__e, SymFn(symshen_4in_1_6), let__9433)


let__9434 := tmp10057
_ = let__9434

tmp10058 := GCons(__e, let__9431, Nil)

tmp10059 := GCons(__e, symshen_4_1m, tmp10058)

tmp10060 := Call2(__e, SymFn(symshen_4comb), let__9428, tmp10059)


ifres10055 = tmp10060


}

ifres10050 = ifres10055


}

ifres10047 = ifres10050


} else {
tmp10063 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10047 = tmp10063


}

ifres10044 = ifres10047


} else {
tmp10065 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10044 = tmp10065


}

let__9426 := ifres10044
_ = let__9426

tmp10126 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9426)


if True == tmp10126 {
tmp10093 := Call1(__e, SymFn(symshen_4ccons_2), V1723)


var ifres10067 Obj

if True == tmp10093 {
tmp10068 := Call1(__e, SymFn(symhead), V1723)


let__9436 := tmp10068
_ = let__9436

tmp10069 := Call1(__e, SymFn(symtail), V1723)


let__9437 := tmp10069
_ = let__9437

tmp10091 := Call2(__e, SymFn(symshen_4hds_a_2), let__9436, symmode)


var ifres10070 Obj

if True == tmp10091 {
tmp10071 := Call1(__e, SymFn(symtail), let__9436)


let__9438 := tmp10071
_ = let__9438

tmp10072 := Call1(__e, SymFn(symshen_4_5hterm_6), let__9438)


let__9439 := tmp10072
_ = let__9439

tmp10089 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9439)


var ifres10073 Obj

if True == tmp10089 {
tmp10074 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10073 = tmp10074


} else {
tmp10075 := Call1(__e, SymFn(symshen_4_5_1out), let__9439)


let__9440 := tmp10075
_ = let__9440

tmp10076 := Call1(__e, SymFn(symshen_4in_1_6), let__9439)


let__9441 := tmp10076
_ = let__9441

tmp10088 := Call2(__e, SymFn(symshen_4hds_a_2), let__9441, sym_7)


var ifres10077 Obj

if True == tmp10088 {
tmp10078 := Call1(__e, SymFn(symtail), let__9441)


let__9442 := tmp10078
_ = let__9442

tmp10079 := Call1(__e, SymFn(sym_5end_6), let__9442)


let__9443 := tmp10079
_ = let__9443

tmp10086 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9443)


var ifres10080 Obj

if True == tmp10086 {
tmp10081 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10080 = tmp10081


} else {
tmp10082 := Call1(__e, SymFn(symshen_4in_1_6), let__9443)


let__9444 := tmp10082
_ = let__9444

tmp10083 := GCons(__e, let__9440, Nil)

tmp10084 := GCons(__e, symshen_4_7m, tmp10083)

tmp10085 := Call2(__e, SymFn(symshen_4comb), let__9437, tmp10084)


ifres10080 = tmp10085


}

ifres10077 = ifres10080


} else {
tmp10087 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10077 = tmp10087


}

ifres10073 = ifres10077


}

ifres10070 = ifres10073


} else {
tmp10090 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10070 = tmp10090


}

ifres10067 = ifres10070


} else {
tmp10092 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10067 = tmp10092


}

let__9435 := ifres10067
_ = let__9435

tmp10124 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9435)


if True == tmp10124 {
tmp10120 := Call1(__e, SymFn(symshen_4ccons_2), V1723)


var ifres10094 Obj

if True == tmp10120 {
tmp10095 := Call1(__e, SymFn(symhead), V1723)


let__9446 := tmp10095
_ = let__9446

tmp10096 := Call1(__e, SymFn(symtail), V1723)


let__9447 := tmp10096
_ = let__9447

tmp10118 := Call2(__e, SymFn(symshen_4hds_a_2), let__9446, symmode)


var ifres10097 Obj

if True == tmp10118 {
tmp10098 := Call1(__e, SymFn(symtail), let__9446)


let__9448 := tmp10098
_ = let__9448

tmp10099 := Call1(__e, SymFn(symshen_4_5hterm_6), let__9448)


let__9449 := tmp10099
_ = let__9449

tmp10116 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9449)


var ifres10100 Obj

if True == tmp10116 {
tmp10101 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10100 = tmp10101


} else {
tmp10102 := Call1(__e, SymFn(symshen_4_5_1out), let__9449)


let__9450 := tmp10102
_ = let__9450

tmp10103 := Call1(__e, SymFn(symshen_4in_1_6), let__9449)


let__9451 := tmp10103
_ = let__9451

tmp10115 := Call2(__e, SymFn(symshen_4hds_a_2), let__9451, sym_1)


var ifres10104 Obj

if True == tmp10115 {
tmp10105 := Call1(__e, SymFn(symtail), let__9451)


let__9452 := tmp10105
_ = let__9452

tmp10106 := Call1(__e, SymFn(sym_5end_6), let__9452)


let__9453 := tmp10106
_ = let__9453

tmp10113 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9453)


var ifres10107 Obj

if True == tmp10113 {
tmp10108 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10107 = tmp10108


} else {
tmp10109 := Call1(__e, SymFn(symshen_4in_1_6), let__9453)


let__9454 := tmp10109
_ = let__9454

tmp10110 := GCons(__e, let__9450, Nil)

tmp10111 := GCons(__e, symshen_4_1m, tmp10110)

tmp10112 := Call2(__e, SymFn(symshen_4comb), let__9447, tmp10111)


ifres10107 = tmp10112


}

ifres10104 = ifres10107


} else {
tmp10114 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10104 = tmp10114


}

ifres10100 = ifres10104


}

ifres10097 = ifres10100


} else {
tmp10117 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10097 = tmp10117


}

ifres10094 = ifres10097


} else {
tmp10119 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10094 = tmp10119


}

let__9445 := ifres10094
_ = let__9445

tmp10122 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9445)


if True == tmp10122 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9445
}


} else {
return let__9435
}


} else {
return let__9426
}


} else {
return let__9417
}


} else {
return let__9405
}


} else {
return let__9402
}


} else {
return let__9399
}


panic("unreachable")
})

tmp10135 := Call2(__e, ns2_1set, symshen_4_5hterm_6, tmp9968)


_ = tmp10135

tmp10136 := MakeNative1(func(__e *ControlFlow, V1780 Obj) Obj {
tmp10137 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

tmp10138 := GCons(__e, sym_5_1_1, Nil)

tmp10139 := GCons(__e, tmp10137, tmp10138)

return TailCall2(__e, SymFn(symelement_2), V1780, tmp10139)


panic("unreachable")
})

tmp10140 := Call2(__e, ns2_1set, symshen_4prolog_1keyword_2, tmp10136)


_ = tmp10140

tmp10141 := MakeNative1(func(__e *ControlFlow, V1781 Obj) Obj {
tmp10149 := PrimGuard1(__e, symsymbol_2, PrimIsSymbol, V1781)

if True == tmp10149 {
return True
} else {
tmp10147 := PrimGuard1(__e, symstring_2, PrimIsString, V1781)

if True == tmp10147 {
return True
} else {
tmp10145 := Call1(__e, SymFn(symboolean_2), V1781)


if True == tmp10145 {
return True
} else {
tmp10143 := PrimGuard1(__e, symnumber_2, PrimIsNumber, V1781)

if True == tmp10143 {
return True
} else {
return TailCall1(__e, SymFn(symempty_2), V1781)
}


}


}


}


panic("unreachable")
})

tmp10150 := Call2(__e, ns2_1set, symatom_2, tmp10141)


_ = tmp10150

tmp10151 := MakeNative1(func(__e *ControlFlow, V1782 Obj) Obj {
tmp10152 := Call1(__e, SymFn(symshen_4_5hterm_6), V1782)


let__9456 := tmp10152
_ = let__9456

tmp10158 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9456)


var ifres10153 Obj

if True == tmp10158 {
tmp10154 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10153 = tmp10154


} else {
tmp10155 := Call1(__e, SymFn(symshen_4_5_1out), let__9456)


let__9457 := tmp10155
_ = let__9457

tmp10156 := Call1(__e, SymFn(symshen_4in_1_6), let__9456)


let__9458 := tmp10156
_ = let__9458

tmp10157 := Call2(__e, SymFn(symshen_4comb), let__9458, let__9457)


ifres10153 = tmp10157


}

let__9455 := ifres10153
_ = let__9455

tmp10160 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9455)


if True == tmp10160 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9455
}


panic("unreachable")
})

tmp10161 := Call2(__e, ns2_1set, symshen_4_5hterm1_6, tmp10151)


_ = tmp10161

tmp10162 := MakeNative1(func(__e *ControlFlow, V1787 Obj) Obj {
tmp10163 := Call1(__e, SymFn(symshen_4_5hterm_6), V1787)


let__9460 := tmp10163
_ = let__9460

tmp10169 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9460)


var ifres10164 Obj

if True == tmp10169 {
tmp10165 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10164 = tmp10165


} else {
tmp10166 := Call1(__e, SymFn(symshen_4_5_1out), let__9460)


let__9461 := tmp10166
_ = let__9461

tmp10167 := Call1(__e, SymFn(symshen_4in_1_6), let__9460)


let__9462 := tmp10167
_ = let__9462

tmp10168 := Call2(__e, SymFn(symshen_4comb), let__9462, let__9461)


ifres10164 = tmp10168


}

let__9459 := ifres10164
_ = let__9459

tmp10171 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9459)


if True == tmp10171 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9459
}


panic("unreachable")
})

tmp10172 := Call2(__e, ns2_1set, symshen_4_5hterm2_6, tmp10162)


_ = tmp10172

tmp10173 := MakeNative1(func(__e *ControlFlow, V1792 Obj) Obj {
tmp10174 := Call1(__e, SymFn(symshen_4_5literal_6), V1792)


let__9464 := tmp10174
_ = let__9464

tmp10187 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9464)


var ifres10175 Obj

if True == tmp10187 {
tmp10176 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10175 = tmp10176


} else {
tmp10177 := Call1(__e, SymFn(symshen_4_5_1out), let__9464)


let__9465 := tmp10177
_ = let__9465

tmp10178 := Call1(__e, SymFn(symshen_4in_1_6), let__9464)


let__9466 := tmp10178
_ = let__9466

tmp10179 := Call1(__e, SymFn(symshen_4_5body_6), let__9466)


let__9467 := tmp10179
_ = let__9467

tmp10186 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9467)


var ifres10180 Obj

if True == tmp10186 {
tmp10181 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10180 = tmp10181


} else {
tmp10182 := Call1(__e, SymFn(symshen_4_5_1out), let__9467)


let__9468 := tmp10182
_ = let__9468

tmp10183 := Call1(__e, SymFn(symshen_4in_1_6), let__9467)


let__9469 := tmp10183
_ = let__9469

tmp10184 := GCons(__e, let__9465, let__9468)

tmp10185 := Call2(__e, SymFn(symshen_4comb), let__9469, tmp10184)


ifres10180 = tmp10185


}

ifres10175 = ifres10180


}

let__9463 := ifres10175
_ = let__9463

tmp10197 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9463)


if True == tmp10197 {
tmp10188 := Call1(__e, SymFn(sym_5e_6), V1792)


let__9471 := tmp10188
_ = let__9471

tmp10193 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9471)


var ifres10189 Obj

if True == tmp10193 {
tmp10190 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10189 = tmp10190


} else {
tmp10191 := Call1(__e, SymFn(symshen_4in_1_6), let__9471)


let__9472 := tmp10191
_ = let__9472

tmp10192 := Call2(__e, SymFn(symshen_4comb), let__9472, Nil)


ifres10189 = tmp10192


}

let__9470 := ifres10189
_ = let__9470

tmp10195 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9470)


if True == tmp10195 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9470
}


} else {
return let__9463
}


panic("unreachable")
})

tmp10198 := Call2(__e, ns2_1set, symshen_4_5body_6, tmp10173)


_ = tmp10198

tmp10199 := MakeNative1(func(__e *ControlFlow, V1803 Obj) Obj {
tmp10204 := Call2(__e, SymFn(symshen_4hds_a_2), V1803, sym_b)


var ifres10200 Obj

if True == tmp10204 {
tmp10201 := Call1(__e, SymFn(symtail), V1803)


let__9474 := tmp10201
_ = let__9474

tmp10202 := Call2(__e, SymFn(symshen_4comb), let__9474, sym_b)


ifres10200 = tmp10202


} else {
tmp10203 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10200 = tmp10203


}

let__9473 := ifres10200
_ = let__9473

tmp10225 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9473)


if True == tmp10225 {
tmp10221 := Call1(__e, SymFn(symshen_4ccons_2), V1803)


var ifres10205 Obj

if True == tmp10221 {
tmp10206 := Call1(__e, SymFn(symhead), V1803)


let__9476 := tmp10206
_ = let__9476

tmp10207 := Call1(__e, SymFn(symtail), V1803)


let__9477 := tmp10207
_ = let__9477

tmp10208 := Call1(__e, SymFn(symshen_4_5bterms_6), let__9476)


let__9478 := tmp10208
_ = let__9478

tmp10219 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9478)


var ifres10209 Obj

if True == tmp10219 {
tmp10210 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10209 = tmp10210


} else {
tmp10211 := Call1(__e, SymFn(symshen_4_5_1out), let__9478)


let__9479 := tmp10211
_ = let__9479

tmp10212 := Call1(__e, SymFn(symshen_4in_1_6), let__9478)


let__9480 := tmp10212
_ = let__9480

tmp10213 := Call1(__e, SymFn(sym_5end_6), let__9480)


let__9481 := tmp10213
_ = let__9481

tmp10218 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9481)


var ifres10214 Obj

if True == tmp10218 {
tmp10215 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10214 = tmp10215


} else {
tmp10216 := Call1(__e, SymFn(symshen_4in_1_6), let__9481)


let__9482 := tmp10216
_ = let__9482

tmp10217 := Call2(__e, SymFn(symshen_4comb), let__9477, let__9479)


ifres10214 = tmp10217


}

ifres10209 = ifres10214


}

ifres10205 = ifres10209


} else {
tmp10220 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10205 = tmp10220


}

let__9475 := ifres10205
_ = let__9475

tmp10223 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9475)


if True == tmp10223 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9475
}


} else {
return let__9473
}


panic("unreachable")
})

tmp10226 := Call2(__e, ns2_1set, symshen_4_5literal_6, tmp10199)


_ = tmp10226

tmp10227 := MakeNative1(func(__e *ControlFlow, V1814 Obj) Obj {
tmp10228 := Call1(__e, SymFn(symshen_4_5bterm_6), V1814)


let__9484 := tmp10228
_ = let__9484

tmp10241 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9484)


var ifres10229 Obj

if True == tmp10241 {
tmp10230 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10229 = tmp10230


} else {
tmp10231 := Call1(__e, SymFn(symshen_4_5_1out), let__9484)


let__9485 := tmp10231
_ = let__9485

tmp10232 := Call1(__e, SymFn(symshen_4in_1_6), let__9484)


let__9486 := tmp10232
_ = let__9486

tmp10233 := Call1(__e, SymFn(symshen_4_5bterms_6), let__9486)


let__9487 := tmp10233
_ = let__9487

tmp10240 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9487)


var ifres10234 Obj

if True == tmp10240 {
tmp10235 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10234 = tmp10235


} else {
tmp10236 := Call1(__e, SymFn(symshen_4_5_1out), let__9487)


let__9488 := tmp10236
_ = let__9488

tmp10237 := Call1(__e, SymFn(symshen_4in_1_6), let__9487)


let__9489 := tmp10237
_ = let__9489

tmp10238 := GCons(__e, let__9485, let__9488)

tmp10239 := Call2(__e, SymFn(symshen_4comb), let__9489, tmp10238)


ifres10234 = tmp10239


}

ifres10229 = ifres10234


}

let__9483 := ifres10229
_ = let__9483

tmp10251 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9483)


if True == tmp10251 {
tmp10242 := Call1(__e, SymFn(sym_5e_6), V1814)


let__9491 := tmp10242
_ = let__9491

tmp10247 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9491)


var ifres10243 Obj

if True == tmp10247 {
tmp10244 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10243 = tmp10244


} else {
tmp10245 := Call1(__e, SymFn(symshen_4in_1_6), let__9491)


let__9492 := tmp10245
_ = let__9492

tmp10246 := Call2(__e, SymFn(symshen_4comb), let__9492, Nil)


ifres10243 = tmp10246


}

let__9490 := ifres10243
_ = let__9490

tmp10249 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9490)


if True == tmp10249 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9490
}


} else {
return let__9483
}


panic("unreachable")
})

tmp10252 := Call2(__e, ns2_1set, symshen_4_5bterms_6, tmp10227)


_ = tmp10252

tmp10253 := MakeNative1(func(__e *ControlFlow, V1825 Obj) Obj {
tmp10254 := Call1(__e, SymFn(symshen_4_5wildcard_6), V1825)


let__9494 := tmp10254
_ = let__9494

tmp10260 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9494)


var ifres10255 Obj

if True == tmp10260 {
tmp10256 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10255 = tmp10256


} else {
tmp10257 := Call1(__e, SymFn(symshen_4_5_1out), let__9494)


let__9495 := tmp10257
_ = let__9495

tmp10258 := Call1(__e, SymFn(symshen_4in_1_6), let__9494)


let__9496 := tmp10258
_ = let__9496

tmp10259 := Call2(__e, SymFn(symshen_4comb), let__9496, let__9495)


ifres10255 = tmp10259


}

let__9493 := ifres10255
_ = let__9493

tmp10292 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9493)


if True == tmp10292 {
tmp10269 := GConsP(__e, V1825)

var ifres10261 Obj

if True == tmp10269 {
tmp10262 := Call1(__e, SymFn(symhead), V1825)


let__9498 := tmp10262
_ = let__9498

tmp10263 := Call1(__e, SymFn(symtail), V1825)


let__9499 := tmp10263
_ = let__9499

tmp10267 := Call1(__e, SymFn(symatom_2), let__9498)


var ifres10264 Obj

if True == tmp10267 {
tmp10265 := Call2(__e, SymFn(symshen_4comb), let__9499, let__9498)


ifres10264 = tmp10265


} else {
tmp10266 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10264 = tmp10266


}

ifres10261 = ifres10264


} else {
tmp10268 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10261 = tmp10268


}

let__9497 := ifres10261
_ = let__9497

tmp10290 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9497)


if True == tmp10290 {
tmp10286 := Call1(__e, SymFn(symshen_4ccons_2), V1825)


var ifres10270 Obj

if True == tmp10286 {
tmp10271 := Call1(__e, SymFn(symhead), V1825)


let__9501 := tmp10271
_ = let__9501

tmp10272 := Call1(__e, SymFn(symtail), V1825)


let__9502 := tmp10272
_ = let__9502

tmp10273 := Call1(__e, SymFn(symshen_4_5bterms_6), let__9501)


let__9503 := tmp10273
_ = let__9503

tmp10284 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9503)


var ifres10274 Obj

if True == tmp10284 {
tmp10275 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10274 = tmp10275


} else {
tmp10276 := Call1(__e, SymFn(symshen_4_5_1out), let__9503)


let__9504 := tmp10276
_ = let__9504

tmp10277 := Call1(__e, SymFn(symshen_4in_1_6), let__9503)


let__9505 := tmp10277
_ = let__9505

tmp10278 := Call1(__e, SymFn(sym_5end_6), let__9505)


let__9506 := tmp10278
_ = let__9506

tmp10283 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9506)


var ifres10279 Obj

if True == tmp10283 {
tmp10280 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10279 = tmp10280


} else {
tmp10281 := Call1(__e, SymFn(symshen_4in_1_6), let__9506)


let__9507 := tmp10281
_ = let__9507

tmp10282 := Call2(__e, SymFn(symshen_4comb), let__9502, let__9504)


ifres10279 = tmp10282


}

ifres10274 = ifres10279


}

ifres10270 = ifres10274


} else {
tmp10285 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10270 = tmp10285


}

let__9500 := ifres10270
_ = let__9500

tmp10288 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9500)


if True == tmp10288 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9500
}


} else {
return let__9497
}


} else {
return let__9493
}


panic("unreachable")
})

tmp10293 := Call2(__e, ns2_1set, symshen_4_5bterm_6, tmp10253)


_ = tmp10293

tmp10294 := MakeNative1(func(__e *ControlFlow, V1841 Obj) Obj {
tmp10304 := GConsP(__e, V1841)

var ifres10295 Obj

if True == tmp10304 {
tmp10296 := Call1(__e, SymFn(symhead), V1841)


let__9509 := tmp10296
_ = let__9509

tmp10297 := Call1(__e, SymFn(symtail), V1841)


let__9510 := tmp10297
_ = let__9510

tmp10302 := GEq(__e, let__9509, sym__)

var ifres10298 Obj

if True == tmp10302 {
tmp10299 := Call1(__e, SymFn(symgensym), symY)


tmp10300 := Call2(__e, SymFn(symshen_4comb), let__9510, tmp10299)


ifres10298 = tmp10300


} else {
tmp10301 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10298 = tmp10301


}

ifres10295 = ifres10298


} else {
tmp10303 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10295 = tmp10303


}

let__9508 := ifres10295
_ = let__9508

tmp10306 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9508)


if True == tmp10306 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9508
}


panic("unreachable")
})

tmp10307 := Call2(__e, ns2_1set, symshen_4_5wildcard_6, tmp10294)


_ = tmp10307

tmp10308 := MakeNative1(func(__e *ControlFlow, V1845 Obj) Obj {
tmp10317 := GConsP(__e, V1845)

var ifres10309 Obj

if True == tmp10317 {
tmp10310 := Call1(__e, SymFn(symhead), V1845)


let__9512 := tmp10310
_ = let__9512

tmp10311 := Call1(__e, SymFn(symtail), V1845)


let__9513 := tmp10311
_ = let__9513

tmp10315 := Call1(__e, SymFn(symshen_4semicolon_2), let__9512)


var ifres10312 Obj

if True == tmp10315 {
tmp10313 := Call2(__e, SymFn(symshen_4comb), let__9513, let__9512)


ifres10312 = tmp10313


} else {
tmp10314 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10312 = tmp10314


}

ifres10309 = ifres10312


} else {
tmp10316 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres10309 = tmp10316


}

let__9511 := ifres10309
_ = let__9511

tmp10319 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__9511)


if True == tmp10319 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__9511
}


panic("unreachable")
})

tmp10320 := Call2(__e, ns2_1set, symshen_4_5sc_6, tmp10308)


_ = tmp10320

tmp10321 := MakeNative2(func(__e *ControlFlow, V1849, V1850 Obj) Obj {
tmp10322 := Call1(__e, SymFn(symgensym), symB)


let__9514 := tmp10322
_ = let__9514

tmp10323 := Call1(__e, SymFn(symgensym), symL)


let__9515 := tmp10323
_ = let__9515

tmp10324 := Call1(__e, SymFn(symgensym), symK)


let__9516 := tmp10324
_ = let__9516

tmp10325 := Call1(__e, SymFn(symgensym), symC)


let__9517 := tmp10325
_ = let__9517

tmp10326 := Call1(__e, SymFn(symshen_4prolog_1parameters), V1850)


let__9518 := tmp10326
_ = let__9518

tmp10327 := Call1(__e, SymFn(symshen_4hascut_2), V1850)


let__9519 := tmp10327
_ = let__9519

tmp10328 := Call(__e, SymFn(symshen_4prolog_1fbody), V1850, let__9518, let__9514, let__9515, let__9516, let__9517, let__9519)


let__9520 := tmp10328
_ = let__9520

var ifres10329 Obj

if True == let__9519 {
tmp10330 := GCons(__e, MakeInteger(1), Nil)

tmp10331 := GCons(__e, let__9516, tmp10330)

tmp10332 := GCons(__e, sym_7, tmp10331)

tmp10333 := GCons(__e, let__9520, Nil)

tmp10334 := GCons(__e, tmp10332, tmp10333)

tmp10335 := GCons(__e, let__9516, tmp10334)

tmp10336 := GCons(__e, symlet, tmp10335)

ifres10329 = tmp10336


} else {
ifres10329 = let__9520


}

let__9521 := ifres10329
_ = let__9521

tmp10337 := GCons(__e, sym_1_6, Nil)

tmp10338 := GCons(__e, let__9517, tmp10337)

tmp10339 := GCons(__e, let__9516, tmp10338)

tmp10340 := GCons(__e, let__9515, tmp10339)

tmp10341 := GCons(__e, let__9514, tmp10340)

tmp10342 := GCons(__e, let__9521, Nil)

tmp10343 := Call2(__e, SymFn(symappend), tmp10341, tmp10342)


tmp10344 := Call2(__e, SymFn(symappend), let__9518, tmp10343)


tmp10345 := GCons(__e, V1849, tmp10344)

tmp10346 := GCons(__e, symdefine, tmp10345)

let__9522 := tmp10346
_ = let__9522

return let__9522


panic("unreachable")
})

tmp10347 := Call2(__e, ns2_1set, symshen_4horn_1clause_1procedure, tmp10321)


_ = tmp10347

tmp10348 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V1862 := __self1
_ = V1862
tmp10356 := GEq(__e, sym_b, V1862)

if True == tmp10356 {
return True
} else {
tmp10354 := GConsP(__e, V1862)

if True == tmp10354 {
tmp10351 := GHd(__e, V1862)

tmp10352 := Call1(__e, SymFn(symshen_4hascut_2), tmp10351)


if True == tmp10352 {
return True
} else {
tmp10349 := GTl(__e, V1862)

if SymFn(symshen_4hascut_2) == __self {
__self1 = tmp10349
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4hascut_2), tmp10349)


}


} else {
return False
}


}


panic("unreachable")
})
return __self
})()

tmp10357 := Call2(__e, ns2_1set, symshen_4hascut_2, tmp10348)


_ = tmp10357

tmp10358 := MakeNative1(func(__e *ControlFlow, V1867 Obj) Obj {
tmp10366 := GConsP(__e, V1867)

var ifres10363 Obj

if True == tmp10366 {
tmp10364 := GHd(__e, V1867)

tmp10365 := GConsP(__e, tmp10364)

ifres10363 = tmp10365


} else {
ifres10363 = False


}

if True == ifres10363 {
tmp10359 := GHd(__e, V1867)

tmp10360 := GHd(__e, tmp10359)

tmp10361 := Call1(__e, SymFn(symlength), tmp10360)


return TailCall1(__e, SymFn(symshen_4parameters), tmp10361)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4prolog_1parameters)
}


panic("unreachable")
})

tmp10367 := Call2(__e, ns2_1set, symshen_4prolog_1parameters, tmp10358)


_ = tmp10367

tmp10368 := MakeNative(func(__e *ControlFlow) {
V1888 := __e.Get(1)
V1889 := __e.Get(2)
V1890 := __e.Get(3)
V1891 := __e.Get(4)
V1892 := __e.Get(5)
V1893 := __e.Get(6)
V1894 := __e.Get(7)
__e.ReturnDirect(func() Obj {
tmp10449 := GEq(__e, Nil, V1888)

var ifres10447 Obj

if True == tmp10449 {
tmp10448 := GEq(__e, True, V1894)

ifres10447 = tmp10448


} else {
ifres10447 = False


}

if True == ifres10447 {
tmp10369 := GCons(__e, V1892, Nil)

tmp10370 := GCons(__e, V1891, tmp10369)

return GCons(__e, symshen_4unlock, tmp10370)


} else {
tmp10445 := GConsP(__e, V1888)

var ifres10428 Obj

if True == tmp10445 {
tmp10443 := GHd(__e, V1888)

tmp10444 := GConsP(__e, tmp10443)

var ifres10429 Obj

if True == tmp10444 {
tmp10440 := GHd(__e, V1888)

tmp10441 := GTl(__e, tmp10440)

tmp10442 := GConsP(__e, tmp10441)

var ifres10430 Obj

if True == tmp10442 {
tmp10436 := GHd(__e, V1888)

tmp10437 := GTl(__e, tmp10436)

tmp10438 := GTl(__e, tmp10437)

tmp10439 := GEq(__e, Nil, tmp10438)

var ifres10431 Obj

if True == tmp10439 {
tmp10434 := GTl(__e, V1888)

tmp10435 := GEq(__e, Nil, tmp10434)

var ifres10432 Obj

if True == tmp10435 {
tmp10433 := GEq(__e, False, V1894)

ifres10432 = tmp10433


} else {
ifres10432 = False


}

ifres10431 = ifres10432


} else {
ifres10431 = False


}

ifres10430 = ifres10431


} else {
ifres10430 = False


}

ifres10429 = ifres10430


} else {
ifres10429 = False


}

ifres10428 = ifres10429


} else {
ifres10428 = False


}

if True == ifres10428 {
tmp10371 := GHd(__e, V1888)

tmp10372 := GHd(__e, tmp10371)

tmp10373 := GHd(__e, V1888)

tmp10374 := GTl(__e, tmp10373)

tmp10375 := GHd(__e, tmp10374)

tmp10376 := Call6(__e, SymFn(symshen_4continue), tmp10372, tmp10375, V1890, V1891, V1892, V1893)


let__9523 := tmp10376
_ = let__9523

tmp10377 := GCons(__e, V1891, Nil)

tmp10378 := GCons(__e, symshen_4unlocked_2, tmp10377)

tmp10379 := GHd(__e, V1888)

tmp10380 := GHd(__e, tmp10379)

tmp10381 := Call5(__e, SymFn(symshen_4compile_1head), symshen_4_7m, tmp10380, V1889, V1890, let__9523)


tmp10382 := GCons(__e, False, Nil)

tmp10383 := GCons(__e, tmp10381, tmp10382)

tmp10384 := GCons(__e, tmp10378, tmp10383)

return GCons(__e, symif, tmp10384)


} else {
tmp10426 := GConsP(__e, V1888)

var ifres10414 Obj

if True == tmp10426 {
tmp10424 := GHd(__e, V1888)

tmp10425 := GConsP(__e, tmp10424)

var ifres10415 Obj

if True == tmp10425 {
tmp10421 := GHd(__e, V1888)

tmp10422 := GTl(__e, tmp10421)

tmp10423 := GConsP(__e, tmp10422)

var ifres10416 Obj

if True == tmp10423 {
tmp10417 := GHd(__e, V1888)

tmp10418 := GTl(__e, tmp10417)

tmp10419 := GTl(__e, tmp10418)

tmp10420 := GEq(__e, Nil, tmp10419)

ifres10416 = tmp10420


} else {
ifres10416 = False


}

ifres10415 = ifres10416


} else {
ifres10415 = False


}

ifres10414 = ifres10415


} else {
ifres10414 = False


}

if True == ifres10414 {
tmp10385 := Call1(__e, SymFn(symgensym), symC)


let__9524 := tmp10385
_ = let__9524

tmp10386 := GHd(__e, V1888)

tmp10387 := GHd(__e, tmp10386)

tmp10388 := GHd(__e, V1888)

tmp10389 := GTl(__e, tmp10388)

tmp10390 := GHd(__e, tmp10389)

tmp10391 := Call6(__e, SymFn(symshen_4continue), tmp10387, tmp10390, V1890, V1891, V1892, V1893)


let__9525 := tmp10391
_ = let__9525

tmp10392 := GCons(__e, V1891, Nil)

tmp10393 := GCons(__e, symshen_4unlocked_2, tmp10392)

tmp10394 := GHd(__e, V1888)

tmp10395 := GHd(__e, tmp10394)

tmp10396 := Call5(__e, SymFn(symshen_4compile_1head), symshen_4_7m, tmp10395, V1889, V1890, let__9525)


tmp10397 := GCons(__e, False, Nil)

tmp10398 := GCons(__e, tmp10396, tmp10397)

tmp10399 := GCons(__e, tmp10393, tmp10398)

tmp10400 := GCons(__e, symif, tmp10399)

tmp10401 := GCons(__e, False, Nil)

tmp10402 := GCons(__e, let__9524, tmp10401)

tmp10403 := GCons(__e, sym_a, tmp10402)

tmp10404 := GTl(__e, V1888)

tmp10405 := Call(__e, SymFn(symshen_4prolog_1fbody), tmp10404, V1889, V1890, V1891, V1892, V1893, V1894)


tmp10406 := GCons(__e, let__9524, Nil)

tmp10407 := GCons(__e, tmp10405, tmp10406)

tmp10408 := GCons(__e, tmp10403, tmp10407)

tmp10409 := GCons(__e, symif, tmp10408)

tmp10410 := GCons(__e, tmp10409, Nil)

tmp10411 := GCons(__e, tmp10400, tmp10410)

tmp10412 := GCons(__e, let__9524, tmp10411)

return GCons(__e, symlet, tmp10412)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.prolog-fbody"))
}


}


}


panic("unreachable")
}())
}, 7)

tmp10450 := Call2(__e, ns2_1set, symshen_4prolog_1fbody, tmp10368)


_ = tmp10450

tmp10451 := MakeNative2(func(__e *ControlFlow, V1898, V1899 Obj) Obj {
tmp10455 := Call1(__e, SymFn(symshen_4locked_2), V1898)


var ifres10453 Obj

if True == tmp10455 {
tmp10454 := Call2(__e, SymFn(symshen_4fits_2), V1899, V1898)


ifres10453 = tmp10454


} else {
ifres10453 = False


}

if True == ifres10453 {
return TailCall1(__e, SymFn(symshen_4openlock), V1898)
} else {
return False
}


panic("unreachable")
})

tmp10456 := Call2(__e, ns2_1set, symshen_4unlock, tmp10451)


_ = tmp10456

tmp10457 := MakeNative1(func(__e *ControlFlow, V1900 Obj) Obj {
tmp10458 := Call1(__e, SymFn(symshen_4unlocked_2), V1900)


return GNot(__e, tmp10458)


panic("unreachable")
})

tmp10459 := Call2(__e, ns2_1set, symshen_4locked_2, tmp10457)


_ = tmp10459

tmp10460 := MakeNative1(func(__e *ControlFlow, V1901 Obj) Obj {
return GVecGet(__e, V1901, MakeInteger(1))
panic("unreachable")
})

tmp10461 := Call2(__e, ns2_1set, symshen_4unlocked_2, tmp10460)


_ = tmp10461

tmp10462 := MakeNative1(func(__e *ControlFlow, V1902 Obj) Obj {
tmp10463 := GVecSet(__e, V1902, MakeInteger(1), True)

_ = tmp10463

return False


panic("unreachable")
})

tmp10464 := Call2(__e, ns2_1set, symshen_4openlock, tmp10462)


_ = tmp10464

tmp10465 := MakeNative2(func(__e *ControlFlow, V1903, V1904 Obj) Obj {
tmp10466 := GVecGet(__e, V1904, MakeInteger(2))

return GEq(__e, V1903, tmp10466)


panic("unreachable")
})

tmp10467 := Call2(__e, ns2_1set, symshen_4fits_2, tmp10465)


_ = tmp10467

tmp10468 := MakeNative4(func(__e *ControlFlow, V1907, V1908, V1909, V1910 Obj) Obj {
tmp10469 := Call1(__e, SymFn(symthaw), V1910)


let__9526 := tmp10469
_ = let__9526

tmp10473 := GEq(__e, let__9526, False)

var ifres10471 Obj

if True == tmp10473 {
tmp10472 := Call1(__e, SymFn(symshen_4unlocked_2), V1908)


ifres10471 = tmp10472


} else {
ifres10471 = False


}

if True == ifres10471 {
return TailCall2(__e, SymFn(symshen_4lock), V1909, V1908)
} else {
return let__9526
}


panic("unreachable")
})

tmp10474 := Call2(__e, ns2_1set, symshen_4cut, tmp10468)


_ = tmp10474

tmp10475 := MakeNative2(func(__e *ControlFlow, V1912, V1913 Obj) Obj {
tmp10476 := GVecSet(__e, V1913, MakeInteger(1), False)

let__9527 := tmp10476
_ = let__9527

tmp10477 := GVecSet(__e, V1913, MakeInteger(2), V1912)

let__9528 := tmp10477
_ = let__9528

return False


panic("unreachable")
})

tmp10478 := Call2(__e, ns2_1set, symshen_4lock, tmp10475)


_ = tmp10478

tmp10479 := MakeNative6(func(__e *ControlFlow, V1916, V1917, V1918, V1919, V1920, V1921 Obj) Obj {
tmp10480 := Call1(__e, SymFn(symshen_4extract_1vars), V1916)


let__9529 := tmp10480
_ = let__9529

tmp10481 := Call1(__e, SymFn(symshen_4extract_1free_1vars), V1917)


let__9530 := tmp10481
_ = let__9530

tmp10482 := Call2(__e, SymFn(symdifference), let__9530, let__9529)


let__9531 := tmp10482
_ = let__9531

tmp10483 := GCons(__e, symshen_4incinfs, Nil)

tmp10484 := Call5(__e, SymFn(symshen_4compile_1body), V1917, V1918, V1919, V1920, V1921)


tmp10485 := GCons(__e, tmp10484, Nil)

tmp10486 := GCons(__e, tmp10483, tmp10485)

tmp10487 := GCons(__e, symdo, tmp10486)

let__9532 := tmp10487
_ = let__9532

return TailCall3(__e, SymFn(symshen_4stpart), let__9531, let__9532, V1918)


panic("unreachable")
})

tmp10488 := Call2(__e, ns2_1set, symshen_4continue, tmp10479)


_ = tmp10488

tmp10489 := MakeNative1(func(__e *ControlFlow, V1928 Obj) Obj {
tmp10520 := GConsP(__e, V1928)

var ifres10505 Obj

if True == tmp10520 {
tmp10518 := GHd(__e, V1928)

tmp10519 := GEq(__e, symlambda, tmp10518)

var ifres10506 Obj

if True == tmp10519 {
tmp10516 := GTl(__e, V1928)

tmp10517 := GConsP(__e, tmp10516)

var ifres10507 Obj

if True == tmp10517 {
tmp10513 := GTl(__e, V1928)

tmp10514 := GTl(__e, tmp10513)

tmp10515 := GConsP(__e, tmp10514)

var ifres10508 Obj

if True == tmp10515 {
tmp10509 := GTl(__e, V1928)

tmp10510 := GTl(__e, tmp10509)

tmp10511 := GTl(__e, tmp10510)

tmp10512 := GEq(__e, Nil, tmp10511)

ifres10508 = tmp10512


} else {
ifres10508 = False


}

ifres10507 = ifres10508


} else {
ifres10507 = False


}

ifres10506 = ifres10507


} else {
ifres10506 = False


}

ifres10505 = ifres10506


} else {
ifres10505 = False


}

if True == ifres10505 {
tmp10490 := GTl(__e, V1928)

tmp10491 := GHd(__e, tmp10490)

tmp10492 := GTl(__e, V1928)

tmp10493 := GTl(__e, tmp10492)

tmp10494 := GHd(__e, tmp10493)

tmp10495 := Call1(__e, SymFn(symshen_4extract_1free_1vars), tmp10494)


return TailCall2(__e, SymFn(symremove), tmp10491, tmp10495)


} else {
tmp10503 := GConsP(__e, V1928)

if True == tmp10503 {
tmp10496 := GHd(__e, V1928)

tmp10497 := Call1(__e, SymFn(symshen_4extract_1free_1vars), tmp10496)


tmp10498 := GTl(__e, V1928)

tmp10499 := Call1(__e, SymFn(symshen_4extract_1free_1vars), tmp10498)


return TailCall2(__e, SymFn(symunion), tmp10497, tmp10499)


} else {
tmp10501 := PrimGuard1(__e, symvariable_2, PrimIsVariable, V1928)

if True == tmp10501 {
return GCons(__e, V1928, Nil)
} else {
return Nil
}


}


}


panic("unreachable")
})

tmp10521 := Call2(__e, ns2_1set, symshen_4extract_1free_1vars, tmp10489)


_ = tmp10521

tmp10522 := (func() Obj {
var __self Obj
__self = MakeNative5(func(__e *ControlFlow, __self1, __self2, __self3, __self4, __self5 Obj) Obj {
__selftop:
V1945 := __self1
_ = V1945
V1946 := __self2
_ = V1946
V1947 := __self3
_ = V1947
V1948 := __self4
_ = V1948
V1949 := __self5
_ = V1949
tmp10554 := GEq(__e, Nil, V1945)

if True == tmp10554 {
tmp10523 := GCons(__e, V1949, Nil)

return GCons(__e, symthaw, tmp10523)


} else {
tmp10552 := GConsP(__e, V1945)

var ifres10549 Obj

if True == tmp10552 {
tmp10550 := GHd(__e, V1945)

tmp10551 := GEq(__e, sym_b, tmp10550)

ifres10549 = tmp10551


} else {
ifres10549 = False


}

if True == ifres10549 {
tmp10524 := GCons(__e, symshen_4cut, Nil)

tmp10525 := GTl(__e, V1945)

tmp10526 := GCons(__e, tmp10524, tmp10525)

if SymFn(symshen_4compile_1body) == __self {
__self1, __self2, __self3, __self4, __self5 = tmp10526, V1946, V1947, V1948, V1949
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4compile_1body), tmp10526, V1946, V1947, V1948, V1949)


} else {
tmp10547 := GConsP(__e, V1945)

var ifres10544 Obj

if True == tmp10547 {
tmp10545 := GTl(__e, V1945)

tmp10546 := GEq(__e, Nil, tmp10545)

ifres10544 = tmp10546


} else {
ifres10544 = False


}

if True == ifres10544 {
tmp10527 := GHd(__e, V1945)

tmp10528 := Call2(__e, SymFn(symshen_4deref_1calls), tmp10527, V1946)


tmp10529 := GCons(__e, V1949, Nil)

tmp10530 := GCons(__e, V1948, tmp10529)

tmp10531 := GCons(__e, V1947, tmp10530)

tmp10532 := GCons(__e, V1946, tmp10531)

return TailCall2(__e, SymFn(symappend), tmp10528, tmp10532)


} else {
tmp10542 := GConsP(__e, V1945)

if True == tmp10542 {
tmp10533 := GHd(__e, V1945)

tmp10534 := Call2(__e, SymFn(symshen_4deref_1calls), tmp10533, V1946)


let__9533 := tmp10534
_ = let__9533

tmp10535 := GTl(__e, V1945)

tmp10536 := Call5(__e, SymFn(symshen_4freeze_1literals), tmp10535, V1946, V1947, V1948, V1949)


tmp10537 := GCons(__e, tmp10536, Nil)

tmp10538 := GCons(__e, V1948, tmp10537)

tmp10539 := GCons(__e, V1947, tmp10538)

tmp10540 := GCons(__e, V1946, tmp10539)

return TailCall2(__e, SymFn(symappend), let__9533, tmp10540)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.compile-fbody"))
}


}


}


}


panic("unreachable")
})
return __self
})()

tmp10555 := Call2(__e, ns2_1set, symshen_4compile_1body, tmp10522)


_ = tmp10555

tmp10556 := (func() Obj {
var __self Obj
__self = MakeNative5(func(__e *ControlFlow, __self1, __self2, __self3, __self4, __self5 Obj) Obj {
__selftop:
V1967 := __self1
_ = V1967
V1968 := __self2
_ = V1968
V1969 := __self3
_ = V1969
V1970 := __self4
_ = V1970
V1971 := __self5
_ = V1971
tmp10578 := GEq(__e, Nil, V1967)

if True == tmp10578 {
return V1971
} else {
tmp10576 := GConsP(__e, V1967)

var ifres10573 Obj

if True == tmp10576 {
tmp10574 := GHd(__e, V1967)

tmp10575 := GEq(__e, sym_b, tmp10574)

ifres10573 = tmp10575


} else {
ifres10573 = False


}

if True == ifres10573 {
tmp10557 := GCons(__e, symshen_4cut, Nil)

tmp10558 := GTl(__e, V1967)

tmp10559 := GCons(__e, tmp10557, tmp10558)

if SymFn(symshen_4freeze_1literals) == __self {
__self1, __self2, __self3, __self4, __self5 = tmp10559, V1968, V1969, V1970, V1971
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4freeze_1literals), tmp10559, V1968, V1969, V1970, V1971)


} else {
tmp10571 := GConsP(__e, V1967)

if True == tmp10571 {
tmp10560 := GHd(__e, V1967)

tmp10561 := Call2(__e, SymFn(symshen_4deref_1calls), tmp10560, V1968)


let__9534 := tmp10561
_ = let__9534

tmp10562 := GTl(__e, V1967)

tmp10563 := Call5(__e, SymFn(symshen_4freeze_1literals), tmp10562, V1968, V1969, V1970, V1971)


tmp10564 := GCons(__e, tmp10563, Nil)

tmp10565 := GCons(__e, V1970, tmp10564)

tmp10566 := GCons(__e, V1969, tmp10565)

tmp10567 := GCons(__e, V1968, tmp10566)

tmp10568 := Call2(__e, SymFn(symappend), let__9534, tmp10567)


tmp10569 := GCons(__e, tmp10568, Nil)

return GCons(__e, symfreeze, tmp10569)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.freeze-literals"))
}


}


}


panic("unreachable")
})
return __self
})()

tmp10579 := Call2(__e, ns2_1set, symshen_4freeze_1literals, tmp10556)


_ = tmp10579

tmp10580 := MakeNative2(func(__e *ControlFlow, V1977, V1978 Obj) Obj {
tmp10594 := GConsP(__e, V1977)

var ifres10591 Obj

if True == tmp10594 {
tmp10592 := GHd(__e, V1977)

tmp10593 := GEq(__e, symfork, tmp10592)

ifres10591 = tmp10593


} else {
ifres10591 = False


}

if True == ifres10591 {
tmp10581 := GTl(__e, V1977)

tmp10582 := Call2(__e, SymFn(symshen_4deref_1forked_1literals), tmp10581, V1978)


tmp10583 := GCons(__e, tmp10582, Nil)

return GCons(__e, symfork, tmp10583)


} else {
tmp10589 := GConsP(__e, V1977)

if True == tmp10589 {
tmp10584 := GHd(__e, V1977)

tmp10585 := MakeNative1(func(__e *ControlFlow, Z1979 Obj) Obj {
return TailCall2(__e, SymFn(symshen_4function_1calls), Z1979, V1978)
panic("unreachable")
})

tmp10586 := GTl(__e, V1977)

tmp10587 := Call2(__e, SymFn(symmap), tmp10585, tmp10586)


return GCons(__e, tmp10584, tmp10587)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.deref-calls"))
}


}


panic("unreachable")
})

tmp10595 := Call2(__e, ns2_1set, symshen_4deref_1calls, tmp10580)


_ = tmp10595

tmp10596 := MakeNative2(func(__e *ControlFlow, V1986, V1987 Obj) Obj {
tmp10606 := GEq(__e, Nil, V1986)

if True == tmp10606 {
return Nil
} else {
tmp10604 := GConsP(__e, V1986)

if True == tmp10604 {
tmp10597 := GHd(__e, V1986)

tmp10598 := Call2(__e, SymFn(symshen_4deref_1calls), tmp10597, V1987)


tmp10599 := GTl(__e, V1986)

tmp10600 := Call2(__e, SymFn(symshen_4deref_1forked_1literals), tmp10599, V1987)


tmp10601 := GCons(__e, tmp10600, Nil)

tmp10602 := GCons(__e, tmp10598, tmp10601)

return GCons(__e, symcons, tmp10602)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("fork requires a list of literals\n"))
}


}


panic("unreachable")
})

tmp10607 := Call2(__e, ns2_1set, symshen_4deref_1forked_1literals, tmp10596)


_ = tmp10607

tmp10608 := MakeNative2(func(__e *ControlFlow, V1990, V1991 Obj) Obj {
tmp10636 := GConsP(__e, V1990)

var ifres10621 Obj

if True == tmp10636 {
tmp10634 := GHd(__e, V1990)

tmp10635 := GEq(__e, symcons, tmp10634)

var ifres10622 Obj

if True == tmp10635 {
tmp10632 := GTl(__e, V1990)

tmp10633 := GConsP(__e, tmp10632)

var ifres10623 Obj

if True == tmp10633 {
tmp10629 := GTl(__e, V1990)

tmp10630 := GTl(__e, tmp10629)

tmp10631 := GConsP(__e, tmp10630)

var ifres10624 Obj

if True == tmp10631 {
tmp10625 := GTl(__e, V1990)

tmp10626 := GTl(__e, tmp10625)

tmp10627 := GTl(__e, tmp10626)

tmp10628 := GEq(__e, Nil, tmp10627)

ifres10624 = tmp10628


} else {
ifres10624 = False


}

ifres10623 = ifres10624


} else {
ifres10623 = False


}

ifres10622 = ifres10623


} else {
ifres10622 = False


}

ifres10621 = ifres10622


} else {
ifres10621 = False


}

if True == ifres10621 {
tmp10609 := GTl(__e, V1990)

tmp10610 := GHd(__e, tmp10609)

tmp10611 := Call2(__e, SymFn(symshen_4function_1calls), tmp10610, V1991)


tmp10612 := GTl(__e, V1990)

tmp10613 := GTl(__e, tmp10612)

tmp10614 := GHd(__e, tmp10613)

tmp10615 := Call2(__e, SymFn(symshen_4function_1calls), tmp10614, V1991)


tmp10616 := GCons(__e, tmp10615, Nil)

tmp10617 := GCons(__e, tmp10611, tmp10616)

return GCons(__e, symcons, tmp10617)


} else {
tmp10619 := GConsP(__e, V1990)

if True == tmp10619 {
return TailCall3(__e, SymFn(symshen_4deref_1terms), V1990, V1991, Nil)
} else {
return V1990
}


}


panic("unreachable")
})

tmp10637 := Call2(__e, ns2_1set, symshen_4function_1calls, tmp10608)


_ = tmp10637

tmp10638 := MakeNative3(func(__e *ControlFlow, V2000, V2001, V2002 Obj) Obj {
tmp10721 := GConsP(__e, V2000)

var ifres10711 Obj

if True == tmp10721 {
tmp10719 := GHd(__e, V2000)

tmp10720 := GEq(__e, MakeInteger(0), tmp10719)

var ifres10712 Obj

if True == tmp10720 {
tmp10717 := GTl(__e, V2000)

tmp10718 := GConsP(__e, tmp10717)

var ifres10713 Obj

if True == tmp10718 {
tmp10714 := GTl(__e, V2000)

tmp10715 := GTl(__e, tmp10714)

tmp10716 := GEq(__e, Nil, tmp10715)

ifres10713 = tmp10716


} else {
ifres10713 = False


}

ifres10712 = ifres10713


} else {
ifres10712 = False


}

ifres10711 = ifres10712


} else {
ifres10711 = False


}

if True == ifres10711 {
tmp10645 := GTl(__e, V2000)

tmp10646 := GHd(__e, tmp10645)

tmp10647 := PrimGuard1(__e, symvariable_2, PrimIsVariable, tmp10646)

if True == tmp10647 {
tmp10639 := GTl(__e, V2000)

return GHd(__e, tmp10639)


} else {
tmp10640 := GTl(__e, V2000)

tmp10641 := GHd(__e, tmp10640)

tmp10642 := Call3(__e, SymFn(symshen_4app), tmp10641, MakeString("\n"), symshen_4s)


return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("attempt to optimise a non-variable "), tmp10642))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("attempt to optimise a non-variable "), tmp10642)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()


}


} else {
tmp10709 := GConsP(__e, V2000)

var ifres10699 Obj

if True == tmp10709 {
tmp10707 := GHd(__e, V2000)

tmp10708 := GEq(__e, MakeInteger(1), tmp10707)

var ifres10700 Obj

if True == tmp10708 {
tmp10705 := GTl(__e, V2000)

tmp10706 := GConsP(__e, tmp10705)

var ifres10701 Obj

if True == tmp10706 {
tmp10702 := GTl(__e, V2000)

tmp10703 := GTl(__e, tmp10702)

tmp10704 := GEq(__e, Nil, tmp10703)

ifres10701 = tmp10704


} else {
ifres10701 = False


}

ifres10700 = ifres10701


} else {
ifres10700 = False


}

ifres10699 = ifres10700


} else {
ifres10699 = False


}

if True == ifres10699 {
tmp10657 := GTl(__e, V2000)

tmp10658 := GHd(__e, tmp10657)

tmp10659 := PrimGuard1(__e, symvariable_2, PrimIsVariable, tmp10658)

if True == tmp10659 {
tmp10648 := GTl(__e, V2000)

tmp10649 := GHd(__e, tmp10648)

tmp10650 := GCons(__e, V2001, Nil)

tmp10651 := GCons(__e, tmp10649, tmp10650)

return GCons(__e, symshen_4lazyderef, tmp10651)


} else {
tmp10652 := GTl(__e, V2000)

tmp10653 := GHd(__e, tmp10652)

tmp10654 := Call3(__e, SymFn(symshen_4app), tmp10653, MakeString("\n"), symshen_4s)


return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("attempt to optimise a non-variable "), tmp10654))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("attempt to optimise a non-variable "), tmp10654)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()


}


} else {
tmp10696 := Call2(__e, SymFn(symelement_2), V2000, V2002)


tmp10697 := GNot(__e, tmp10696)

var ifres10694 Obj

if True == tmp10697 {
tmp10695 := PrimGuard1(__e, symvariable_2, PrimIsVariable, V2000)

ifres10694 = tmp10695


} else {
ifres10694 = False


}

if True == ifres10694 {
tmp10660 := GCons(__e, V2001, Nil)

tmp10661 := GCons(__e, V2000, tmp10660)

return GCons(__e, symshen_4deref, tmp10661)


} else {
tmp10692 := GConsP(__e, V2000)

var ifres10677 Obj

if True == tmp10692 {
tmp10690 := GHd(__e, V2000)

tmp10691 := GEq(__e, symlambda, tmp10690)

var ifres10678 Obj

if True == tmp10691 {
tmp10688 := GTl(__e, V2000)

tmp10689 := GConsP(__e, tmp10688)

var ifres10679 Obj

if True == tmp10689 {
tmp10685 := GTl(__e, V2000)

tmp10686 := GTl(__e, tmp10685)

tmp10687 := GConsP(__e, tmp10686)

var ifres10680 Obj

if True == tmp10687 {
tmp10681 := GTl(__e, V2000)

tmp10682 := GTl(__e, tmp10681)

tmp10683 := GTl(__e, tmp10682)

tmp10684 := GEq(__e, Nil, tmp10683)

ifres10680 = tmp10684


} else {
ifres10680 = False


}

ifres10679 = ifres10680


} else {
ifres10679 = False


}

ifres10678 = ifres10679


} else {
ifres10678 = False


}

ifres10677 = ifres10678


} else {
ifres10677 = False


}

if True == ifres10677 {
tmp10662 := GTl(__e, V2000)

tmp10663 := GHd(__e, tmp10662)

tmp10664 := GTl(__e, V2000)

tmp10665 := GTl(__e, tmp10664)

tmp10666 := GHd(__e, tmp10665)

tmp10667 := GTl(__e, V2000)

tmp10668 := GHd(__e, tmp10667)

tmp10669 := GCons(__e, tmp10668, V2002)

tmp10670 := Call3(__e, SymFn(symshen_4deref_1terms), tmp10666, V2001, tmp10669)


tmp10671 := GCons(__e, tmp10670, Nil)

tmp10672 := GCons(__e, tmp10663, tmp10671)

return GCons(__e, symlambda, tmp10672)


} else {
tmp10675 := GConsP(__e, V2000)

if True == tmp10675 {
tmp10673 := MakeNative1(func(__e *ControlFlow, Z2003 Obj) Obj {
return TailCall3(__e, SymFn(symshen_4deref_1terms), Z2003, V2001, V2002)
panic("unreachable")
})

return TailCall2(__e, SymFn(symmap), tmp10673, V2000)


} else {
return V2000
}


}


}


}


}


panic("unreachable")
})

tmp10722 := Call2(__e, ns2_1set, symshen_4deref_1terms, tmp10638)


_ = tmp10722

tmp10723 := (func() Obj {
var __self Obj
__self = MakeNative5(func(__e *ControlFlow, __self1, __self2, __self3, __self4, __self5 Obj) Obj {
__selftop:
V2021 := __self1
_ = V2021
V2022 := __self2
_ = V2022
V2023 := __self3
_ = V2023
V2024 := __self4
_ = V2024
V2025 := __self5
_ = V2025
tmp10869 := GEq(__e, Nil, V2022)

var ifres10867 Obj

if True == tmp10869 {
tmp10868 := GEq(__e, Nil, V2023)

ifres10867 = tmp10868


} else {
ifres10867 = False


}

if True == ifres10867 {
return V2025
} else {
tmp10865 := GConsP(__e, V2022)

var ifres10849 Obj

if True == tmp10865 {
tmp10863 := GHd(__e, V2022)

tmp10864 := GConsP(__e, tmp10863)

var ifres10850 Obj

if True == tmp10864 {
tmp10860 := GHd(__e, V2022)

tmp10861 := GHd(__e, tmp10860)

tmp10862 := GEq(__e, symshen_4_7m, tmp10861)

var ifres10851 Obj

if True == tmp10862 {
tmp10857 := GHd(__e, V2022)

tmp10858 := GTl(__e, tmp10857)

tmp10859 := GConsP(__e, tmp10858)

var ifres10852 Obj

if True == tmp10859 {
tmp10853 := GHd(__e, V2022)

tmp10854 := GTl(__e, tmp10853)

tmp10855 := GTl(__e, tmp10854)

tmp10856 := GEq(__e, Nil, tmp10855)

ifres10852 = tmp10856


} else {
ifres10852 = False


}

ifres10851 = ifres10852


} else {
ifres10851 = False


}

ifres10850 = ifres10851


} else {
ifres10850 = False


}

ifres10849 = ifres10850


} else {
ifres10849 = False


}

if True == ifres10849 {
tmp10724 := GHd(__e, V2022)

tmp10725 := GTl(__e, tmp10724)

tmp10726 := GHd(__e, tmp10725)

tmp10727 := GTl(__e, V2022)

tmp10728 := GCons(__e, V2021, tmp10727)

tmp10729 := GCons(__e, tmp10726, tmp10728)

tmp10730 := GCons(__e, symshen_4_7m, tmp10729)

if SymFn(symshen_4compile_1head) == __self {
__self1, __self2, __self3, __self4, __self5 = V2021, tmp10730, V2023, V2024, V2025
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4compile_1head), V2021, tmp10730, V2023, V2024, V2025)


} else {
tmp10847 := GConsP(__e, V2022)

var ifres10831 Obj

if True == tmp10847 {
tmp10845 := GHd(__e, V2022)

tmp10846 := GConsP(__e, tmp10845)

var ifres10832 Obj

if True == tmp10846 {
tmp10842 := GHd(__e, V2022)

tmp10843 := GHd(__e, tmp10842)

tmp10844 := GEq(__e, symshen_4_1m, tmp10843)

var ifres10833 Obj

if True == tmp10844 {
tmp10839 := GHd(__e, V2022)

tmp10840 := GTl(__e, tmp10839)

tmp10841 := GConsP(__e, tmp10840)

var ifres10834 Obj

if True == tmp10841 {
tmp10835 := GHd(__e, V2022)

tmp10836 := GTl(__e, tmp10835)

tmp10837 := GTl(__e, tmp10836)

tmp10838 := GEq(__e, Nil, tmp10837)

ifres10834 = tmp10838


} else {
ifres10834 = False


}

ifres10833 = ifres10834


} else {
ifres10833 = False


}

ifres10832 = ifres10833


} else {
ifres10832 = False


}

ifres10831 = ifres10832


} else {
ifres10831 = False


}

if True == ifres10831 {
tmp10731 := GHd(__e, V2022)

tmp10732 := GTl(__e, tmp10731)

tmp10733 := GHd(__e, tmp10732)

tmp10734 := GTl(__e, V2022)

tmp10735 := GCons(__e, V2021, tmp10734)

tmp10736 := GCons(__e, tmp10733, tmp10735)

tmp10737 := GCons(__e, symshen_4_1m, tmp10736)

if SymFn(symshen_4compile_1head) == __self {
__self1, __self2, __self3, __self4, __self5 = V2021, tmp10737, V2023, V2024, V2025
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4compile_1head), V2021, tmp10737, V2023, V2024, V2025)


} else {
tmp10829 := GConsP(__e, V2022)

var ifres10826 Obj

if True == tmp10829 {
tmp10827 := GHd(__e, V2022)

tmp10828 := GEq(__e, symshen_4_1m, tmp10827)

ifres10826 = tmp10828


} else {
ifres10826 = False


}

if True == ifres10826 {
tmp10738 := GTl(__e, V2022)

if SymFn(symshen_4compile_1head) == __self {
__self1, __self2, __self3, __self4, __self5 = symshen_4_1m, tmp10738, V2023, V2024, V2025
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4compile_1head), symshen_4_1m, tmp10738, V2023, V2024, V2025)


} else {
tmp10824 := GConsP(__e, V2022)

var ifres10821 Obj

if True == tmp10824 {
tmp10822 := GHd(__e, V2022)

tmp10823 := GEq(__e, symshen_4_7m, tmp10822)

ifres10821 = tmp10823


} else {
ifres10821 = False


}

if True == ifres10821 {
tmp10739 := GTl(__e, V2022)

if SymFn(symshen_4compile_1head) == __self {
__self1, __self2, __self3, __self4, __self5 = symshen_4_7m, tmp10739, V2023, V2024, V2025
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4compile_1head), symshen_4_7m, tmp10739, V2023, V2024, V2025)


} else {
tmp10819 := GConsP(__e, V2022)

var ifres10814 Obj

if True == tmp10819 {
tmp10818 := GConsP(__e, V2023)

var ifres10815 Obj

if True == tmp10818 {
tmp10816 := GHd(__e, V2022)

tmp10817 := Call1(__e, SymFn(symshen_4wildcard_2), tmp10816)


ifres10815 = tmp10817


} else {
ifres10815 = False


}

ifres10814 = ifres10815


} else {
ifres10814 = False


}

if True == ifres10814 {
tmp10740 := GTl(__e, V2022)

tmp10741 := GTl(__e, V2023)

if SymFn(symshen_4compile_1head) == __self {
__self1, __self2, __self3, __self4, __self5 = V2021, tmp10740, tmp10741, V2024, V2025
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4compile_1head), V2021, tmp10740, tmp10741, V2024, V2025)


} else {
tmp10812 := GConsP(__e, V2022)

var ifres10809 Obj

if True == tmp10812 {
tmp10810 := GHd(__e, V2022)

tmp10811 := PrimGuard1(__e, symvariable_2, PrimIsVariable, tmp10810)

ifres10809 = tmp10811


} else {
ifres10809 = False


}

if True == ifres10809 {
return TailCall5(__e, SymFn(symshen_4variable_1case), V2021, V2022, V2023, V2024, V2025)
} else {
tmp10807 := GEq(__e, symshen_4_1m, V2021)

var ifres10802 Obj

if True == tmp10807 {
tmp10806 := GConsP(__e, V2022)

var ifres10803 Obj

if True == tmp10806 {
tmp10804 := GHd(__e, V2022)

tmp10805 := Call1(__e, SymFn(symatom_2), tmp10804)


ifres10803 = tmp10805


} else {
ifres10803 = False


}

ifres10802 = ifres10803


} else {
ifres10802 = False


}

if True == ifres10802 {
return TailCall4(__e, SymFn(symshen_4atom_1case_1minus), V2022, V2023, V2024, V2025)
} else {
tmp10800 := GEq(__e, symshen_4_1m, V2021)

var ifres10776 Obj

if True == tmp10800 {
tmp10799 := GConsP(__e, V2022)

var ifres10777 Obj

if True == tmp10799 {
tmp10797 := GHd(__e, V2022)

tmp10798 := GConsP(__e, tmp10797)

var ifres10778 Obj

if True == tmp10798 {
tmp10794 := GHd(__e, V2022)

tmp10795 := GHd(__e, tmp10794)

tmp10796 := GEq(__e, symcons, tmp10795)

var ifres10779 Obj

if True == tmp10796 {
tmp10791 := GHd(__e, V2022)

tmp10792 := GTl(__e, tmp10791)

tmp10793 := GConsP(__e, tmp10792)

var ifres10780 Obj

if True == tmp10793 {
tmp10787 := GHd(__e, V2022)

tmp10788 := GTl(__e, tmp10787)

tmp10789 := GTl(__e, tmp10788)

tmp10790 := GConsP(__e, tmp10789)

var ifres10781 Obj

if True == tmp10790 {
tmp10782 := GHd(__e, V2022)

tmp10783 := GTl(__e, tmp10782)

tmp10784 := GTl(__e, tmp10783)

tmp10785 := GTl(__e, tmp10784)

tmp10786 := GEq(__e, Nil, tmp10785)

ifres10781 = tmp10786


} else {
ifres10781 = False


}

ifres10780 = ifres10781


} else {
ifres10780 = False


}

ifres10779 = ifres10780


} else {
ifres10779 = False


}

ifres10778 = ifres10779


} else {
ifres10778 = False


}

ifres10777 = ifres10778


} else {
ifres10777 = False


}

ifres10776 = ifres10777


} else {
ifres10776 = False


}

if True == ifres10776 {
return TailCall4(__e, SymFn(symshen_4cons_1case_1minus), V2022, V2023, V2024, V2025)
} else {
tmp10774 := GEq(__e, symshen_4_7m, V2021)

var ifres10769 Obj

if True == tmp10774 {
tmp10773 := GConsP(__e, V2022)

var ifres10770 Obj

if True == tmp10773 {
tmp10771 := GHd(__e, V2022)

tmp10772 := Call1(__e, SymFn(symatom_2), tmp10771)


ifres10770 = tmp10772


} else {
ifres10770 = False


}

ifres10769 = ifres10770


} else {
ifres10769 = False


}

if True == ifres10769 {
return TailCall4(__e, SymFn(symshen_4atom_1case_1plus), V2022, V2023, V2024, V2025)
} else {
tmp10767 := GEq(__e, symshen_4_7m, V2021)

var ifres10743 Obj

if True == tmp10767 {
tmp10766 := GConsP(__e, V2022)

var ifres10744 Obj

if True == tmp10766 {
tmp10764 := GHd(__e, V2022)

tmp10765 := GConsP(__e, tmp10764)

var ifres10745 Obj

if True == tmp10765 {
tmp10761 := GHd(__e, V2022)

tmp10762 := GHd(__e, tmp10761)

tmp10763 := GEq(__e, symcons, tmp10762)

var ifres10746 Obj

if True == tmp10763 {
tmp10758 := GHd(__e, V2022)

tmp10759 := GTl(__e, tmp10758)

tmp10760 := GConsP(__e, tmp10759)

var ifres10747 Obj

if True == tmp10760 {
tmp10754 := GHd(__e, V2022)

tmp10755 := GTl(__e, tmp10754)

tmp10756 := GTl(__e, tmp10755)

tmp10757 := GConsP(__e, tmp10756)

var ifres10748 Obj

if True == tmp10757 {
tmp10749 := GHd(__e, V2022)

tmp10750 := GTl(__e, tmp10749)

tmp10751 := GTl(__e, tmp10750)

tmp10752 := GTl(__e, tmp10751)

tmp10753 := GEq(__e, Nil, tmp10752)

ifres10748 = tmp10753


} else {
ifres10748 = False


}

ifres10747 = ifres10748


} else {
ifres10747 = False


}

ifres10746 = ifres10747


} else {
ifres10746 = False


}

ifres10745 = ifres10746


} else {
ifres10745 = False


}

ifres10744 = ifres10745


} else {
ifres10744 = False


}

ifres10743 = ifres10744


} else {
ifres10743 = False


}

if True == ifres10743 {
return TailCall4(__e, SymFn(symshen_4cons_1case_1plus), V2022, V2023, V2024, V2025)
} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.compile-head"))
}


}


}


}


}


}


}


}


}


}


}


panic("unreachable")
})
return __self
})()

tmp10870 := Call2(__e, ns2_1set, symshen_4compile_1head, tmp10723)


_ = tmp10870

tmp10871 := MakeNative5(func(__e *ControlFlow, V2036, V2037, V2038, V2039, V2040 Obj) Obj {
tmp10891 := GConsP(__e, V2037)

var ifres10889 Obj

if True == tmp10891 {
tmp10890 := GConsP(__e, V2038)

ifres10889 = tmp10890


} else {
ifres10889 = False


}

if True == ifres10889 {
tmp10886 := GHd(__e, V2038)

tmp10887 := PrimGuard1(__e, symvariable_2, PrimIsVariable, tmp10886)

if True == tmp10887 {
tmp10872 := GTl(__e, V2037)

tmp10873 := GTl(__e, V2038)

tmp10874 := GHd(__e, V2038)

tmp10875 := GHd(__e, V2037)

tmp10876 := Call3(__e, SymFn(symsubst), tmp10874, tmp10875, V2040)


return TailCall5(__e, SymFn(symshen_4compile_1head), V2036, tmp10872, tmp10873, V2039, tmp10876)


} else {
tmp10877 := GHd(__e, V2037)

tmp10878 := GHd(__e, V2038)

tmp10879 := GTl(__e, V2037)

tmp10880 := GTl(__e, V2038)

tmp10881 := Call5(__e, SymFn(symshen_4compile_1head), V2036, tmp10879, tmp10880, V2039, V2040)


tmp10882 := GCons(__e, tmp10881, Nil)

tmp10883 := GCons(__e, tmp10878, tmp10882)

tmp10884 := GCons(__e, tmp10877, tmp10883)

return GCons(__e, symlet, tmp10884)


}


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.variable-case"))
}


panic("unreachable")
})

tmp10892 := Call2(__e, ns2_1set, symshen_4variable_1case, tmp10871)


_ = tmp10892

tmp10893 := MakeNative4(func(__e *ControlFlow, V2049, V2050, V2051, V2052 Obj) Obj {
tmp10916 := GConsP(__e, V2049)

var ifres10914 Obj

if True == tmp10916 {
tmp10915 := GConsP(__e, V2050)

ifres10914 = tmp10915


} else {
ifres10914 = False


}

if True == ifres10914 {
tmp10894 := Call1(__e, SymFn(symgensym), symTm)


let__9535 := tmp10894
_ = let__9535

tmp10895 := GHd(__e, V2050)

tmp10896 := GCons(__e, V2051, Nil)

tmp10897 := GCons(__e, tmp10895, tmp10896)

tmp10898 := GCons(__e, symshen_4lazyderef, tmp10897)

tmp10899 := GHd(__e, V2049)

tmp10900 := GCons(__e, tmp10899, Nil)

tmp10901 := GCons(__e, let__9535, tmp10900)

tmp10902 := GCons(__e, sym_a, tmp10901)

tmp10903 := GTl(__e, V2049)

tmp10904 := GTl(__e, V2050)

tmp10905 := Call5(__e, SymFn(symshen_4compile_1head), symshen_4_1m, tmp10903, tmp10904, V2051, V2052)


tmp10906 := GCons(__e, False, Nil)

tmp10907 := GCons(__e, tmp10905, tmp10906)

tmp10908 := GCons(__e, tmp10902, tmp10907)

tmp10909 := GCons(__e, symif, tmp10908)

tmp10910 := GCons(__e, tmp10909, Nil)

tmp10911 := GCons(__e, tmp10898, tmp10910)

tmp10912 := GCons(__e, let__9535, tmp10911)

return GCons(__e, symlet, tmp10912)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.atom-case-minus"))
}


panic("unreachable")
})

tmp10917 := Call2(__e, ns2_1set, symshen_4atom_1case_1minus, tmp10893)


_ = tmp10917

tmp10918 := MakeNative4(func(__e *ControlFlow, V2062, V2063, V2064, V2065 Obj) Obj {
tmp10976 := GConsP(__e, V2062)

var ifres10952 Obj

if True == tmp10976 {
tmp10974 := GHd(__e, V2062)

tmp10975 := GConsP(__e, tmp10974)

var ifres10953 Obj

if True == tmp10975 {
tmp10971 := GHd(__e, V2062)

tmp10972 := GHd(__e, tmp10971)

tmp10973 := GEq(__e, symcons, tmp10972)

var ifres10954 Obj

if True == tmp10973 {
tmp10968 := GHd(__e, V2062)

tmp10969 := GTl(__e, tmp10968)

tmp10970 := GConsP(__e, tmp10969)

var ifres10955 Obj

if True == tmp10970 {
tmp10964 := GHd(__e, V2062)

tmp10965 := GTl(__e, tmp10964)

tmp10966 := GTl(__e, tmp10965)

tmp10967 := GConsP(__e, tmp10966)

var ifres10956 Obj

if True == tmp10967 {
tmp10959 := GHd(__e, V2062)

tmp10960 := GTl(__e, tmp10959)

tmp10961 := GTl(__e, tmp10960)

tmp10962 := GTl(__e, tmp10961)

tmp10963 := GEq(__e, Nil, tmp10962)

var ifres10957 Obj

if True == tmp10963 {
tmp10958 := GConsP(__e, V2063)

ifres10957 = tmp10958


} else {
ifres10957 = False


}

ifres10956 = ifres10957


} else {
ifres10956 = False


}

ifres10955 = ifres10956


} else {
ifres10955 = False


}

ifres10954 = ifres10955


} else {
ifres10954 = False


}

ifres10953 = ifres10954


} else {
ifres10953 = False


}

ifres10952 = ifres10953


} else {
ifres10952 = False


}

if True == ifres10952 {
tmp10919 := Call1(__e, SymFn(symgensym), symTm)


let__9536 := tmp10919
_ = let__9536

tmp10920 := GHd(__e, V2063)

tmp10921 := GCons(__e, V2064, Nil)

tmp10922 := GCons(__e, tmp10920, tmp10921)

tmp10923 := GCons(__e, symshen_4lazyderef, tmp10922)

tmp10924 := GCons(__e, let__9536, Nil)

tmp10925 := GCons(__e, symcons_2, tmp10924)

tmp10926 := GHd(__e, V2062)

tmp10927 := GTl(__e, tmp10926)

tmp10928 := GHd(__e, tmp10927)

tmp10929 := GHd(__e, V2062)

tmp10930 := GTl(__e, tmp10929)

tmp10931 := GTl(__e, tmp10930)

tmp10932 := GHd(__e, tmp10931)

tmp10933 := GTl(__e, V2062)

tmp10934 := GCons(__e, tmp10932, tmp10933)

tmp10935 := GCons(__e, tmp10928, tmp10934)

tmp10936 := GCons(__e, let__9536, Nil)

tmp10937 := GCons(__e, symhd, tmp10936)

tmp10938 := GCons(__e, let__9536, Nil)

tmp10939 := GCons(__e, symtl, tmp10938)

tmp10940 := GTl(__e, V2063)

tmp10941 := GCons(__e, tmp10939, tmp10940)

tmp10942 := GCons(__e, tmp10937, tmp10941)

tmp10943 := Call5(__e, SymFn(symshen_4compile_1head), symshen_4_1m, tmp10935, tmp10942, V2064, V2065)


tmp10944 := GCons(__e, False, Nil)

tmp10945 := GCons(__e, tmp10943, tmp10944)

tmp10946 := GCons(__e, tmp10925, tmp10945)

tmp10947 := GCons(__e, symif, tmp10946)

tmp10948 := GCons(__e, tmp10947, Nil)

tmp10949 := GCons(__e, tmp10923, tmp10948)

tmp10950 := GCons(__e, let__9536, tmp10949)

return GCons(__e, symlet, tmp10950)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.cons-case-minus"))
}


panic("unreachable")
})

tmp10977 := Call2(__e, ns2_1set, symshen_4cons_1case_1minus, tmp10918)


_ = tmp10977

tmp10978 := MakeNative4(func(__e *ControlFlow, V2075, V2076, V2077, V2078 Obj) Obj {
tmp11021 := GConsP(__e, V2075)

var ifres11019 Obj

if True == tmp11021 {
tmp11020 := GConsP(__e, V2076)

ifres11019 = tmp11020


} else {
ifres11019 = False


}

if True == ifres11019 {
tmp10979 := Call1(__e, SymFn(symgensym), symTm)


let__9537 := tmp10979
_ = let__9537

tmp10980 := Call1(__e, SymFn(symgensym), symGoTo)


let__9538 := tmp10980
_ = let__9538

tmp10981 := GHd(__e, V2076)

tmp10982 := GCons(__e, V2077, Nil)

tmp10983 := GCons(__e, tmp10981, tmp10982)

tmp10984 := GCons(__e, symshen_4lazyderef, tmp10983)

tmp10985 := GTl(__e, V2075)

tmp10986 := GTl(__e, V2076)

tmp10987 := Call5(__e, SymFn(symshen_4compile_1head), symshen_4_7m, tmp10985, tmp10986, V2077, V2078)


tmp10988 := GCons(__e, tmp10987, Nil)

tmp10989 := GCons(__e, symfreeze, tmp10988)

tmp10990 := GHd(__e, V2075)

tmp10991 := GCons(__e, tmp10990, Nil)

tmp10992 := GCons(__e, let__9537, tmp10991)

tmp10993 := GCons(__e, sym_a, tmp10992)

tmp10994 := GCons(__e, let__9538, Nil)

tmp10995 := GCons(__e, symthaw, tmp10994)

tmp10996 := GCons(__e, let__9537, Nil)

tmp10997 := GCons(__e, symshen_4pvar_2, tmp10996)

tmp10998 := GHd(__e, V2075)

tmp10999 := Call1(__e, SymFn(symshen_4demode), tmp10998)


tmp11000 := GCons(__e, let__9538, Nil)

tmp11001 := GCons(__e, V2077, tmp11000)

tmp11002 := GCons(__e, tmp10999, tmp11001)

tmp11003 := GCons(__e, let__9537, tmp11002)

tmp11004 := GCons(__e, symshen_4bind_b, tmp11003)

tmp11005 := GCons(__e, False, Nil)

tmp11006 := GCons(__e, tmp11004, tmp11005)

tmp11007 := GCons(__e, tmp10997, tmp11006)

tmp11008 := GCons(__e, symif, tmp11007)

tmp11009 := GCons(__e, tmp11008, Nil)

tmp11010 := GCons(__e, tmp10995, tmp11009)

tmp11011 := GCons(__e, tmp10993, tmp11010)

tmp11012 := GCons(__e, symif, tmp11011)

tmp11013 := GCons(__e, tmp11012, Nil)

tmp11014 := GCons(__e, tmp10989, tmp11013)

tmp11015 := GCons(__e, let__9538, tmp11014)

tmp11016 := GCons(__e, tmp10984, tmp11015)

tmp11017 := GCons(__e, let__9537, tmp11016)

return GCons(__e, symlet, tmp11017)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.atom-case-plus"))
}


panic("unreachable")
})

tmp11022 := Call2(__e, ns2_1set, symshen_4atom_1case_1plus, tmp10978)


_ = tmp11022

tmp11023 := MakeNative4(func(__e *ControlFlow, V2089, V2090, V2091, V2092 Obj) Obj {
tmp11108 := GConsP(__e, V2089)

var ifres11084 Obj

if True == tmp11108 {
tmp11106 := GHd(__e, V2089)

tmp11107 := GConsP(__e, tmp11106)

var ifres11085 Obj

if True == tmp11107 {
tmp11103 := GHd(__e, V2089)

tmp11104 := GHd(__e, tmp11103)

tmp11105 := GEq(__e, symcons, tmp11104)

var ifres11086 Obj

if True == tmp11105 {
tmp11100 := GHd(__e, V2089)

tmp11101 := GTl(__e, tmp11100)

tmp11102 := GConsP(__e, tmp11101)

var ifres11087 Obj

if True == tmp11102 {
tmp11096 := GHd(__e, V2089)

tmp11097 := GTl(__e, tmp11096)

tmp11098 := GTl(__e, tmp11097)

tmp11099 := GConsP(__e, tmp11098)

var ifres11088 Obj

if True == tmp11099 {
tmp11091 := GHd(__e, V2089)

tmp11092 := GTl(__e, tmp11091)

tmp11093 := GTl(__e, tmp11092)

tmp11094 := GTl(__e, tmp11093)

tmp11095 := GEq(__e, Nil, tmp11094)

var ifres11089 Obj

if True == tmp11095 {
tmp11090 := GConsP(__e, V2090)

ifres11089 = tmp11090


} else {
ifres11089 = False


}

ifres11088 = ifres11089


} else {
ifres11088 = False


}

ifres11087 = ifres11088


} else {
ifres11087 = False


}

ifres11086 = ifres11087


} else {
ifres11086 = False


}

ifres11085 = ifres11086


} else {
ifres11085 = False


}

ifres11084 = ifres11085


} else {
ifres11084 = False


}

if True == ifres11084 {
tmp11024 := Call1(__e, SymFn(symgensym), symTm)


let__9539 := tmp11024
_ = let__9539

tmp11025 := Call1(__e, SymFn(symgensym), symGoTo)


let__9540 := tmp11025
_ = let__9540

tmp11026 := GHd(__e, V2089)

tmp11027 := GTl(__e, tmp11026)

tmp11028 := GHd(__e, tmp11027)

tmp11029 := GHd(__e, V2089)

tmp11030 := GTl(__e, tmp11029)

tmp11031 := GTl(__e, tmp11030)

tmp11032 := GHd(__e, tmp11031)

tmp11033 := GCons(__e, tmp11028, tmp11032)

tmp11034 := Call1(__e, SymFn(symshen_4extract_1vars), tmp11033)


let__9541 := tmp11034
_ = let__9541

tmp11035 := GHd(__e, V2089)

tmp11036 := Call1(__e, SymFn(symshen_4tame), tmp11035)


let__9542 := tmp11036
_ = let__9542

tmp11037 := Call1(__e, SymFn(symshen_4extract_1vars), let__9542)


let__9543 := tmp11037
_ = let__9543

tmp11038 := GHd(__e, V2090)

tmp11039 := GCons(__e, V2091, Nil)

tmp11040 := GCons(__e, tmp11038, tmp11039)

tmp11041 := GCons(__e, symshen_4lazyderef, tmp11040)

tmp11042 := GTl(__e, V2089)

tmp11043 := GTl(__e, V2090)

tmp11044 := Call5(__e, SymFn(symshen_4compile_1head), symshen_4_7m, tmp11042, tmp11043, V2091, V2092)


tmp11045 := Call2(__e, SymFn(symshen_4goto), let__9541, tmp11044)


tmp11046 := GCons(__e, let__9539, Nil)

tmp11047 := GCons(__e, symcons_2, tmp11046)

tmp11048 := GHd(__e, V2089)

tmp11049 := GTl(__e, tmp11048)

tmp11050 := GCons(__e, let__9539, Nil)

tmp11051 := GCons(__e, symhd, tmp11050)

tmp11052 := GCons(__e, let__9539, Nil)

tmp11053 := GCons(__e, symtl, tmp11052)

tmp11054 := GCons(__e, tmp11053, Nil)

tmp11055 := GCons(__e, tmp11051, tmp11054)

tmp11056 := Call2(__e, SymFn(symshen_4invoke), let__9540, let__9541)


tmp11057 := Call5(__e, SymFn(symshen_4compile_1head), symshen_4_7m, tmp11049, tmp11055, V2091, tmp11056)


tmp11058 := GCons(__e, let__9539, Nil)

tmp11059 := GCons(__e, symshen_4pvar_2, tmp11058)

tmp11060 := Call1(__e, SymFn(symshen_4demode), let__9542)


tmp11061 := Call2(__e, SymFn(symshen_4invoke), let__9540, let__9541)


tmp11062 := GCons(__e, tmp11061, Nil)

tmp11063 := GCons(__e, symfreeze, tmp11062)

tmp11064 := GCons(__e, tmp11063, Nil)

tmp11065 := GCons(__e, V2091, tmp11064)

tmp11066 := GCons(__e, tmp11060, tmp11065)

tmp11067 := GCons(__e, let__9539, tmp11066)

tmp11068 := GCons(__e, symshen_4bind_b, tmp11067)

tmp11069 := Call3(__e, SymFn(symshen_4stpart), let__9543, tmp11068, V2091)


tmp11070 := GCons(__e, False, Nil)

tmp11071 := GCons(__e, tmp11069, tmp11070)

tmp11072 := GCons(__e, tmp11059, tmp11071)

tmp11073 := GCons(__e, symif, tmp11072)

tmp11074 := GCons(__e, tmp11073, Nil)

tmp11075 := GCons(__e, tmp11057, tmp11074)

tmp11076 := GCons(__e, tmp11047, tmp11075)

tmp11077 := GCons(__e, symif, tmp11076)

tmp11078 := GCons(__e, tmp11077, Nil)

tmp11079 := GCons(__e, tmp11045, tmp11078)

tmp11080 := GCons(__e, let__9540, tmp11079)

tmp11081 := GCons(__e, tmp11041, tmp11080)

tmp11082 := GCons(__e, let__9539, tmp11081)

return GCons(__e, symlet, tmp11082)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.cons-case-plus"))
}


panic("unreachable")
})

tmp11109 := Call2(__e, ns2_1set, symshen_4cons_1case_1plus, tmp11023)


_ = tmp11109

tmp11110 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V2098 := __self1
_ = V2098
tmp11141 := GConsP(__e, V2098)

var ifres11131 Obj

if True == tmp11141 {
tmp11139 := GHd(__e, V2098)

tmp11140 := GEq(__e, symshen_4_7m, tmp11139)

var ifres11132 Obj

if True == tmp11140 {
tmp11137 := GTl(__e, V2098)

tmp11138 := GConsP(__e, tmp11137)

var ifres11133 Obj

if True == tmp11138 {
tmp11134 := GTl(__e, V2098)

tmp11135 := GTl(__e, tmp11134)

tmp11136 := GEq(__e, Nil, tmp11135)

ifres11133 = tmp11136


} else {
ifres11133 = False


}

ifres11132 = ifres11133


} else {
ifres11132 = False


}

ifres11131 = ifres11132


} else {
ifres11131 = False


}

if True == ifres11131 {
tmp11111 := GTl(__e, V2098)

tmp11112 := GHd(__e, tmp11111)

if SymFn(symshen_4demode) == __self {
__self1 = tmp11112
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4demode), tmp11112)


} else {
tmp11129 := GConsP(__e, V2098)

var ifres11119 Obj

if True == tmp11129 {
tmp11127 := GHd(__e, V2098)

tmp11128 := GEq(__e, symshen_4_1m, tmp11127)

var ifres11120 Obj

if True == tmp11128 {
tmp11125 := GTl(__e, V2098)

tmp11126 := GConsP(__e, tmp11125)

var ifres11121 Obj

if True == tmp11126 {
tmp11122 := GTl(__e, V2098)

tmp11123 := GTl(__e, tmp11122)

tmp11124 := GEq(__e, Nil, tmp11123)

ifres11121 = tmp11124


} else {
ifres11121 = False


}

ifres11120 = ifres11121


} else {
ifres11120 = False


}

ifres11119 = ifres11120


} else {
ifres11119 = False


}

if True == ifres11119 {
tmp11113 := GTl(__e, V2098)

tmp11114 := GHd(__e, tmp11113)

if SymFn(symshen_4demode) == __self {
__self1 = tmp11114
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4demode), tmp11114)


} else {
tmp11117 := GConsP(__e, V2098)

if True == tmp11117 {
tmp11115 := MakeNative1(func(__e *ControlFlow, Z2099 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4demode), Z2099)
panic("unreachable")
})

return TailCall2(__e, SymFn(symmap), tmp11115, V2098)


} else {
return V2098
}


}


}


panic("unreachable")
})
return __self
})()

tmp11142 := Call2(__e, ns2_1set, symshen_4demode, tmp11110)


_ = tmp11142

tmp11143 := MakeNative1(func(__e *ControlFlow, V2100 Obj) Obj {
tmp11148 := Call1(__e, SymFn(symshen_4wildcard_2), V2100)


if True == tmp11148 {
return TailCall1(__e, SymFn(symgensym), symY)
} else {
tmp11146 := GConsP(__e, V2100)

if True == tmp11146 {
tmp11144 := MakeNative1(func(__e *ControlFlow, Z2101 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4tame), Z2101)
panic("unreachable")
})

return TailCall2(__e, SymFn(symmap), tmp11144, V2100)


} else {
return V2100
}


}


panic("unreachable")
})

tmp11149 := Call2(__e, ns2_1set, symshen_4tame, tmp11143)


_ = tmp11149

tmp11150 := MakeNative2(func(__e *ControlFlow, V2102, V2103 Obj) Obj {
tmp11153 := GEq(__e, Nil, V2102)

if True == tmp11153 {
tmp11151 := GCons(__e, V2103, Nil)

return GCons(__e, symfreeze, tmp11151)


} else {
return TailCall2(__e, SymFn(symshen_4goto_1h), V2102, V2103)
}


panic("unreachable")
})

tmp11154 := Call2(__e, ns2_1set, symshen_4goto, tmp11150)


_ = tmp11154

tmp11155 := MakeNative2(func(__e *ControlFlow, V2104, V2105 Obj) Obj {
tmp11164 := GEq(__e, Nil, V2104)

if True == tmp11164 {
return V2105
} else {
tmp11162 := GConsP(__e, V2104)

if True == tmp11162 {
tmp11156 := GHd(__e, V2104)

tmp11157 := GTl(__e, V2104)

tmp11158 := Call2(__e, SymFn(symshen_4goto_1h), tmp11157, V2105)


tmp11159 := GCons(__e, tmp11158, Nil)

tmp11160 := GCons(__e, tmp11156, tmp11159)

return GCons(__e, symlambda, tmp11160)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4goto_1h)
}


}


panic("unreachable")
})

tmp11165 := Call2(__e, ns2_1set, symshen_4goto_1h, tmp11155)


_ = tmp11165

tmp11166 := MakeNative2(func(__e *ControlFlow, V2106, V2107 Obj) Obj {
tmp11169 := GEq(__e, Nil, V2107)

if True == tmp11169 {
tmp11167 := GCons(__e, V2106, Nil)

return GCons(__e, symthaw, tmp11167)


} else {
return GCons(__e, V2106, V2107)
}


panic("unreachable")
})

tmp11170 := Call2(__e, ns2_1set, symshen_4invoke, tmp11166)


_ = tmp11170

tmp11171 := MakeNative1(func(__e *ControlFlow, V2108 Obj) Obj {
return GEq(__e, V2108, sym__)
panic("unreachable")
})

tmp11172 := Call2(__e, ns2_1set, symshen_4wildcard_2, tmp11171)


_ = tmp11172

tmp11173 := MakeNative1(func(__e *ControlFlow, V2109 Obj) Obj {
tmp11178 := GVectorP(__e, V2109)

if True == tmp11178 {
tmp11174 := MakeNative0(func(__e *ControlFlow) Obj {
return GVecGet(__e, V2109, MakeInteger(0))
panic("unreachable")
})

tmp11175 := MakeNative1(func(__e *ControlFlow, Z2110 Obj) Obj {
return symshen_4not_1pvar
panic("unreachable")
})

tmp11176 := Call2(__e, try_1catch, tmp11174, tmp11175)


return GEq(__e, tmp11176, symshen_4pvar)


} else {
return False
}


panic("unreachable")
})

tmp11179 := Call2(__e, ns2_1set, symshen_4pvar_2, tmp11173)


_ = tmp11179

tmp11180 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V2111 := __self1
_ = V2111
V2112 := __self2
_ = V2112
tmp11186 := Call1(__e, SymFn(symshen_4pvar_2), V2111)


if True == tmp11186 {
tmp11181 := GVecGet(__e, V2111, MakeInteger(1))

tmp11182 := GVecGet(__e, V2112, tmp11181)

let__9544 := tmp11182
_ = let__9544

tmp11184 := GEq(__e, let__9544, symshen_4_1null_1)

if True == tmp11184 {
return V2111
} else {
if SymFn(symshen_4lazyderef) == __self {
__self1, __self2 = let__9544, V2112
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4lazyderef), let__9544, V2112)
}


} else {
return V2111
}


panic("unreachable")
})
return __self
})()

tmp11187 := Call2(__e, ns2_1set, symshen_4lazyderef, tmp11180)


_ = tmp11187

tmp11188 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V2114 := __self1
_ = V2114
V2115 := __self2
_ = V2115
tmp11200 := GConsP(__e, V2114)

if True == tmp11200 {
tmp11189 := GHd(__e, V2114)

tmp11190 := Call2(__e, SymFn(symshen_4deref), tmp11189, V2115)


tmp11191 := GTl(__e, V2114)

tmp11192 := Call2(__e, SymFn(symshen_4deref), tmp11191, V2115)


return GCons(__e, tmp11190, tmp11192)


} else {
tmp11198 := Call1(__e, SymFn(symshen_4pvar_2), V2114)


if True == tmp11198 {
tmp11193 := GVecGet(__e, V2114, MakeInteger(1))

tmp11194 := GVecGet(__e, V2115, tmp11193)

let__9545 := tmp11194
_ = let__9545

tmp11196 := GEq(__e, let__9545, symshen_4_1null_1)

if True == tmp11196 {
return V2114
} else {
if SymFn(symshen_4deref) == __self {
__self1, __self2 = let__9545, V2115
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4deref), let__9545, V2115)
}


} else {
return V2114
}


}


panic("unreachable")
})
return __self
})()

tmp11201 := Call2(__e, ns2_1set, symshen_4deref, tmp11188)


_ = tmp11201

tmp11202 := MakeNative4(func(__e *ControlFlow, V2117, V2118, V2119, V2120 Obj) Obj {
tmp11203 := Call3(__e, SymFn(symshen_4bindv), V2117, V2118, V2119)


let__9546 := tmp11203
_ = let__9546

tmp11204 := Call1(__e, SymFn(symthaw), V2120)


let__9547 := tmp11204
_ = let__9547

tmp11206 := GEq(__e, let__9547, False)

if True == tmp11206 {
return TailCall3(__e, SymFn(symshen_4unwind), V2117, V2119, let__9547)
} else {
return let__9547
}


panic("unreachable")
})

tmp11207 := Call2(__e, ns2_1set, symshen_4bind_b, tmp11202)


_ = tmp11207

tmp11208 := MakeNative3(func(__e *ControlFlow, V2123, V2124, V2125 Obj) Obj {
tmp11209 := GVecGet(__e, V2123, MakeInteger(1))

return GVecSet(__e, V2125, tmp11209, V2124)


panic("unreachable")
})

tmp11210 := Call2(__e, ns2_1set, symshen_4bindv, tmp11208)


_ = tmp11210

tmp11211 := MakeNative3(func(__e *ControlFlow, V2126, V2127, V2128 Obj) Obj {
tmp11212 := GVecGet(__e, V2126, MakeInteger(1))

tmp11213 := GVecSet(__e, V2127, tmp11212, symshen_4_1null_1)

_ = tmp11213

return V2128


panic("unreachable")
})

tmp11214 := Call2(__e, ns2_1set, symshen_4unwind, tmp11211)


_ = tmp11214

tmp11215 := MakeNative3(func(__e *ControlFlow, V2137, V2138, V2139 Obj) Obj {
tmp11230 := GEq(__e, Nil, V2137)

if True == tmp11230 {
return V2138
} else {
tmp11228 := GConsP(__e, V2137)

if True == tmp11228 {
tmp11216 := GHd(__e, V2137)

tmp11217 := GCons(__e, V2139, Nil)

tmp11218 := GCons(__e, symshen_4newpv, tmp11217)

tmp11219 := GTl(__e, V2137)

tmp11220 := Call3(__e, SymFn(symshen_4stpart), tmp11219, V2138, V2139)


tmp11221 := GCons(__e, tmp11220, Nil)

tmp11222 := GCons(__e, V2139, tmp11221)

tmp11223 := GCons(__e, symshen_4gc, tmp11222)

tmp11224 := GCons(__e, tmp11223, Nil)

tmp11225 := GCons(__e, tmp11218, tmp11224)

tmp11226 := GCons(__e, tmp11216, tmp11225)

return GCons(__e, symlet, tmp11226)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.stpart"))
}


}


panic("unreachable")
})

tmp11231 := Call2(__e, ns2_1set, symshen_4stpart, tmp11215)


_ = tmp11231

tmp11232 := MakeNative2(func(__e *ControlFlow, V2140, V2141 Obj) Obj {
tmp11236 := GEq(__e, V2141, False)

if True == tmp11236 {
tmp11233 := Call1(__e, SymFn(symshen_4ticket_1number), V2140)


let__9548 := tmp11233
_ = let__9548

tmp11234 := Call2(__e, SymFn(symshen_4decrement_1ticket), let__9548, V2140)


_ = tmp11234

return V2141


} else {
return V2141
}


panic("unreachable")
})

tmp11237 := Call2(__e, ns2_1set, symshen_4gc, tmp11232)


_ = tmp11237

tmp11238 := MakeNative2(func(__e *ControlFlow, V2143, V2144 Obj) Obj {
return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symaddress_1_6) {
return PrimVectorSet(V2144, MakeInteger(1), GSub(__e, V2143, MakeInteger(1)))
}
__typedArg0 := V2144
__typedArg1 := MakeInteger(1)
__typedArg2 := GSub(__e, V2143, MakeInteger(1))
return Call3(__e, SymFn(symaddress_1_6), __typedArg0, __typedArg1, __typedArg2)
})()


panic("unreachable")
})

tmp11240 := Call2(__e, ns2_1set, symshen_4decrement_1ticket, tmp11238)


_ = tmp11240

tmp11241 := MakeNative1(func(__e *ControlFlow, V2145 Obj) Obj {
tmp11242 := Call1(__e, SymFn(symshen_4ticket_1number), V2145)


let__9549 := tmp11242
_ = let__9549

tmp11243 := Call1(__e, SymFn(symshen_4make_1prolog_1variable), let__9549)


let__9550 := tmp11243
_ = let__9550

tmp11244 := Call2(__e, SymFn(symshen_4nextticket), V2145, let__9549)


let__9551 := tmp11244
_ = let__9551

return let__9550


panic("unreachable")
})

tmp11245 := Call2(__e, ns2_1set, symshen_4newpv, tmp11241)


_ = tmp11245

tmp11246 := MakeNative1(func(__e *ControlFlow, V2149 Obj) Obj {
return GVecGet(__e, V2149, MakeInteger(1))
panic("unreachable")
})

tmp11247 := Call2(__e, ns2_1set, symshen_4ticket_1number, tmp11246)


_ = tmp11247

tmp11248 := MakeNative2(func(__e *ControlFlow, V2150, V2151 Obj) Obj {
tmp11249 := GVecSet(__e, V2150, V2151, symshen_4_1null_1)

let__9552 := tmp11249
_ = let__9552

return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symaddress_1_6) {
return PrimVectorSet(let__9552, MakeInteger(1), GAdd(__e, V2151, MakeInteger(1)))
}
__typedArg0 := let__9552
__typedArg1 := MakeInteger(1)
__typedArg2 := GAdd(__e, V2151, MakeInteger(1))
return Call3(__e, SymFn(symaddress_1_6), __typedArg0, __typedArg1, __typedArg2)
})()


panic("unreachable")
})

tmp11251 := Call2(__e, ns2_1set, symshen_4nextticket, tmp11248)


_ = tmp11251

tmp11252 := MakeNative1(func(__e *ControlFlow, V2153 Obj) Obj {
tmp11253 := PrimGuard1(__e, symabsvector, PrimAbsvector, MakeInteger(2))

tmp11254 := GVecSet(__e, tmp11253, MakeInteger(0), symshen_4pvar)

return GVecSet(__e, tmp11254, MakeInteger(1), V2153)


panic("unreachable")
})

tmp11255 := Call2(__e, ns2_1set, symshen_4make_1prolog_1variable, tmp11252)


_ = tmp11255

tmp11256 := MakeNative1(func(__e *ControlFlow, V2154 Obj) Obj {
tmp11257 := GVecGet(__e, V2154, MakeInteger(1))

tmp11258 := Call3(__e, SymFn(symshen_4app), tmp11257, MakeString(""), symshen_4a)


return PrimGuard2(__e, symcn, PrimStringConcat, MakeString("Var"), tmp11258)


panic("unreachable")
})

tmp11259 := Call2(__e, ns2_1set, symshen_4pvar, tmp11256)


_ = tmp11259

tmp11260 := MakeNative0(func(__e *ControlFlow) Obj {
tmp11261 := GValue(__e, symshen_4_dinfs_d)

return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symset) {
return PrimSet(symshen_4_dinfs_d, GAdd(__e, MakeInteger(1), tmp11261))
}
__typedArg0 := symshen_4_dinfs_d
__typedArg1 := GAdd(__e, MakeInteger(1), tmp11261)
return Call2(__e, SymFn(symset), __typedArg0, __typedArg1)
})()


panic("unreachable")
})

tmp11263 := Call2(__e, ns2_1set, symshen_4incinfs, tmp11260)


_ = tmp11263

tmp11264 := MakeNative1(func(__e *ControlFlow, V2155 Obj) Obj {
tmp11270 := PrimGuard1(__e, syminteger_2, PrimIsInteger, V2155)

var ifres11268 Obj

if True == tmp11270 {
ifres11268 = GGt(__e, V2155, MakeInteger(0))


} else {
ifres11268 = False


}

if True == ifres11268 {
return PrimGuard2(__e, symset, PrimSet, symshen_4_dsize_1prolog_1vector_d, V2155)
} else {
tmp11265 := Call3(__e, SymFn(symshen_4app), V2155, MakeString(""), symshen_4a)


return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("prolog vector size: size should be a positive integer; not "), tmp11265))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("prolog vector size: size should be a positive integer; not "), tmp11265)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()


}


panic("unreachable")
})

tmp11271 := Call2(__e, ns2_1set, symshen_4prolog_1vector_1size, tmp11264)


_ = tmp11271

tmp11272 := (func() Obj {
var __self Obj
__self = MakeNative4(func(__e *ControlFlow, __self1, __self2, __self3, __self4 Obj) Obj {
__selftop:
V2167 := __self1
_ = V2167
V2168 := __self2
_ = V2168
V2169 := __self3
_ = V2169
V2170 := __self4
_ = V2170
tmp11299 := GEq(__e, V2167, V2168)

if True == tmp11299 {
return TailCall1(__e, SymFn(symthaw), V2170)
} else {
tmp11297 := Call1(__e, SymFn(symshen_4pvar_2), V2167)


var ifres11293 Obj

if True == tmp11297 {
tmp11294 := Call2(__e, SymFn(symshen_4deref), V2168, V2169)


tmp11295 := Call2(__e, SymFn(symshen_4occurs_1check_2), V2167, tmp11294)


ifres11293 = GNot(__e, tmp11295)


} else {
ifres11293 = False


}

if True == ifres11293 {
return TailCall4(__e, SymFn(symshen_4bind_b), V2167, V2168, V2169, V2170)
} else {
tmp11291 := Call1(__e, SymFn(symshen_4pvar_2), V2168)


var ifres11287 Obj

if True == tmp11291 {
tmp11288 := Call2(__e, SymFn(symshen_4deref), V2167, V2169)


tmp11289 := Call2(__e, SymFn(symshen_4occurs_1check_2), V2168, tmp11288)


ifres11287 = GNot(__e, tmp11289)


} else {
ifres11287 = False


}

if True == ifres11287 {
return TailCall4(__e, SymFn(symshen_4bind_b), V2168, V2167, V2169, V2170)
} else {
tmp11285 := GConsP(__e, V2167)

var ifres11283 Obj

if True == tmp11285 {
tmp11284 := GConsP(__e, V2168)

ifres11283 = tmp11284


} else {
ifres11283 = False


}

if True == ifres11283 {
tmp11273 := GHd(__e, V2167)

tmp11274 := Call2(__e, SymFn(symshen_4lazyderef), tmp11273, V2169)


tmp11275 := GHd(__e, V2168)

tmp11276 := Call2(__e, SymFn(symshen_4lazyderef), tmp11275, V2169)


tmp11277 := MakeNative0(func(__e *ControlFlow) Obj {
tmp11278 := GTl(__e, V2167)

tmp11279 := Call2(__e, SymFn(symshen_4lazyderef), tmp11278, V2169)


tmp11280 := GTl(__e, V2168)

tmp11281 := Call2(__e, SymFn(symshen_4lazyderef), tmp11280, V2169)


return TailCall4(__e, SymFn(symshen_4lzy_a_b), tmp11279, tmp11281, V2169, V2170)


panic("unreachable")
})

if SymFn(symshen_4lzy_a_b) == __self {
__self1, __self2, __self3, __self4 = tmp11274, tmp11276, V2169, tmp11277
__e.Tick()
goto __selftop
}
return TailCall4(__e, SymFn(symshen_4lzy_a_b), tmp11274, tmp11276, V2169, tmp11277)


} else {
return False
}


}


}


}


panic("unreachable")
})
return __self
})()

tmp11300 := Call2(__e, ns2_1set, symshen_4lzy_a_b, tmp11272)


_ = tmp11300

tmp11301 := (func() Obj {
var __self Obj
__self = MakeNative4(func(__e *ControlFlow, __self1, __self2, __self3, __self4 Obj) Obj {
__selftop:
V2182 := __self1
_ = V2182
V2183 := __self2
_ = V2183
V2184 := __self3
_ = V2184
V2185 := __self4
_ = V2185
tmp11320 := GEq(__e, V2182, V2183)

if True == tmp11320 {
return TailCall1(__e, SymFn(symthaw), V2185)
} else {
tmp11318 := Call1(__e, SymFn(symshen_4pvar_2), V2182)


if True == tmp11318 {
return TailCall4(__e, SymFn(symshen_4bind_b), V2182, V2183, V2184, V2185)
} else {
tmp11316 := Call1(__e, SymFn(symshen_4pvar_2), V2183)


if True == tmp11316 {
return TailCall4(__e, SymFn(symshen_4bind_b), V2183, V2182, V2184, V2185)
} else {
tmp11314 := GConsP(__e, V2182)

var ifres11312 Obj

if True == tmp11314 {
tmp11313 := GConsP(__e, V2183)

ifres11312 = tmp11313


} else {
ifres11312 = False


}

if True == ifres11312 {
tmp11302 := GHd(__e, V2182)

tmp11303 := Call2(__e, SymFn(symshen_4lazyderef), tmp11302, V2184)


tmp11304 := GHd(__e, V2183)

tmp11305 := Call2(__e, SymFn(symshen_4lazyderef), tmp11304, V2184)


tmp11306 := MakeNative0(func(__e *ControlFlow) Obj {
tmp11307 := GTl(__e, V2182)

tmp11308 := Call2(__e, SymFn(symshen_4lazyderef), tmp11307, V2184)


tmp11309 := GTl(__e, V2183)

tmp11310 := Call2(__e, SymFn(symshen_4lazyderef), tmp11309, V2184)


return TailCall4(__e, SymFn(symshen_4lzy_a), tmp11308, tmp11310, V2184, V2185)


panic("unreachable")
})

if SymFn(symshen_4lzy_a) == __self {
__self1, __self2, __self3, __self4 = tmp11303, tmp11305, V2184, tmp11306
__e.Tick()
goto __selftop
}
return TailCall4(__e, SymFn(symshen_4lzy_a), tmp11303, tmp11305, V2184, tmp11306)


} else {
return False
}


}


}


}


panic("unreachable")
})
return __self
})()

tmp11321 := Call2(__e, ns2_1set, symshen_4lzy_a, tmp11301)


_ = tmp11321

tmp11322 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V2191 := __self1
_ = V2191
V2192 := __self2
_ = V2192
tmp11330 := GEq(__e, V2191, V2192)

if True == tmp11330 {
return True
} else {
tmp11328 := GConsP(__e, V2192)

if True == tmp11328 {
tmp11325 := GHd(__e, V2192)

tmp11326 := Call2(__e, SymFn(symshen_4occurs_1check_2), V2191, tmp11325)


if True == tmp11326 {
return True
} else {
tmp11323 := GTl(__e, V2192)

if SymFn(symshen_4occurs_1check_2) == __self {
__self1, __self2 = V2191, tmp11323
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4occurs_1check_2), V2191, tmp11323)


}


} else {
return False
}


}


panic("unreachable")
})
return __self
})()

tmp11331 := Call2(__e, ns2_1set, symshen_4occurs_1check_2, tmp11322)


_ = tmp11331

tmp11332 := MakeNative5(func(__e *ControlFlow, V2193, V2194, V2195, V2196, V2197 Obj) Obj {
tmp11333 := Call1(__e, V2193, V2194)


tmp11334 := Call1(__e, tmp11333, V2195)


tmp11335 := Call1(__e, tmp11334, V2196)


return TailCall1(__e, tmp11335, V2197)


panic("unreachable")
})

tmp11336 := Call2(__e, ns2_1set, symcall, tmp11332)


_ = tmp11336

tmp11337 := MakeNative5(func(__e *ControlFlow, V2204, V2205, V2206, V2207, V2208 Obj) Obj {
return TailCall2(__e, SymFn(symshen_4deref), V2204, V2205)
panic("unreachable")
})

tmp11338 := Call2(__e, ns2_1set, symreturn, tmp11337)


_ = tmp11338

tmp11339 := MakeNative5(func(__e *ControlFlow, V2215, V2216, V2217, V2218, V2219 Obj) Obj {
if True == V2215 {
return TailCall1(__e, SymFn(symthaw), V2219)
} else {
return False
}
panic("unreachable")
})

tmp11341 := Call2(__e, ns2_1set, symwhen, tmp11339)


_ = tmp11341

tmp11342 := MakeNative6(func(__e *ControlFlow, V2220, V2221, V2222, V2223, V2224, V2225 Obj) Obj {
tmp11343 := Call2(__e, SymFn(symshen_4lazyderef), V2220, V2222)


tmp11344 := Call2(__e, SymFn(symshen_4lazyderef), V2221, V2222)


return TailCall4(__e, SymFn(symshen_4lzy_a), tmp11343, tmp11344, V2222, V2225)


panic("unreachable")
})

tmp11345 := Call2(__e, ns2_1set, symis, tmp11342)


_ = tmp11345

tmp11346 := MakeNative6(func(__e *ControlFlow, V2226, V2227, V2228, V2229, V2230, V2231 Obj) Obj {
tmp11347 := Call2(__e, SymFn(symshen_4lazyderef), V2226, V2228)


tmp11348 := Call2(__e, SymFn(symshen_4lazyderef), V2227, V2228)


return TailCall4(__e, SymFn(symshen_4lzy_a_b), tmp11347, tmp11348, V2228, V2231)


panic("unreachable")
})

tmp11349 := Call2(__e, ns2_1set, symis_b, tmp11346)


_ = tmp11349

tmp11350 := MakeNative6(func(__e *ControlFlow, V2236, V2237, V2238, V2239, V2240, V2241 Obj) Obj {
return TailCall4(__e, SymFn(symshen_4bind_b), V2236, V2237, V2238, V2241)
panic("unreachable")
})

tmp11351 := Call2(__e, ns2_1set, symbind, tmp11350)


_ = tmp11351

tmp11352 := MakeNative5(func(__e *ControlFlow, V2242, V2243, V2244, V2245, V2246 Obj) Obj {
tmp11354 := Call2(__e, SymFn(symshen_4lazyderef), V2242, V2243)


tmp11355 := Call1(__e, SymFn(symshen_4pvar_2), tmp11354)


if True == tmp11355 {
return TailCall1(__e, SymFn(symthaw), V2246)
} else {
return False
}


panic("unreachable")
})

tmp11356 := Call2(__e, ns2_1set, symvar_2, tmp11352)


_ = tmp11356

tmp11357 := MakeNative1(func(__e *ControlFlow, V2249 Obj) Obj {
return MakeString("|prolog vector|")
panic("unreachable")
})

tmp11358 := Call2(__e, ns2_1set, symshen_4print_1prolog_1vector, tmp11357)


_ = tmp11358

tmp11359 := (func() Obj {
var __self Obj
__self = MakeNative5(func(__e *ControlFlow, __self1, __self2, __self3, __self4, __self5 Obj) Obj {
__selftop:
V2268 := __self1
_ = V2268
V2269 := __self2
_ = V2269
V2270 := __self3
_ = V2270
V2271 := __self4
_ = V2271
V2272 := __self5
_ = V2272
tmp11371 := GEq(__e, Nil, V2268)

if True == tmp11371 {
return False
} else {
tmp11369 := GConsP(__e, V2268)

if True == tmp11369 {
tmp11360 := GHd(__e, V2268)

tmp11361 := Call1(__e, tmp11360, V2269)


tmp11362 := Call1(__e, tmp11361, V2270)


tmp11363 := Call1(__e, tmp11362, V2271)


tmp11364 := Call1(__e, tmp11363, V2272)


let__9553 := tmp11364
_ = let__9553

tmp11367 := GEq(__e, let__9553, False)

if True == tmp11367 {
tmp11365 := GTl(__e, V2268)

if SymFn(symfork) == __self {
__self1, __self2, __self3, __self4, __self5 = tmp11365, V2269, V2270, V2271, V2272
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symfork), tmp11365, V2269, V2270, V2271, V2272)


} else {
return let__9553
}


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("fork expects a list of literals\n"))
}


}


panic("unreachable")
})
return __self
})()

tmp11372 := Call2(__e, ns2_1set, symfork, tmp11359)


_ = tmp11372

tmp11373 := MakeNative(func(__e *ControlFlow) {
V2274 := __e.Get(1)
V2275 := __e.Get(2)
V2276 := __e.Get(3)
V2277 := __e.Get(4)
V2278 := __e.Get(5)
V2279 := __e.Get(6)
V2280 := __e.Get(7)
__e.ReturnDirect(func() Obj {
tmp11379 := Call1(__e, SymFn(symshen_4unlocked_2), V2278)


if True == tmp11379 {
tmp11374 := Call1(__e, SymFn(symshen_4newpv), V2277)


let__9554 := tmp11374
_ = let__9554

tmp11375 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp11375

tmp11376 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4findall_1h), V2274, V2275, V2276, let__9554, V2277, V2278, V2279, V2280)
return nil
panic("unreachable")
})

tmp11377 := Call6(__e, SymFn(symis), let__9554, Nil, V2277, V2278, V2279, tmp11376)


return TailCall2(__e, SymFn(symshen_4gc), V2277, tmp11377)


} else {
return False
}


panic("unreachable")
}())
}, 7)

tmp11380 := Call2(__e, ns2_1set, symfindall, tmp11373)


_ = tmp11380

tmp11381 := MakeNative(func(__e *ControlFlow) {
V2282 := __e.Get(1)
V2283 := __e.Get(2)
V2284 := __e.Get(3)
V2285 := __e.Get(4)
V2286 := __e.Get(5)
V2287 := __e.Get(6)
V2288 := __e.Get(7)
V2289 := __e.Get(8)
__e.ReturnDirect(func() Obj {
tmp11386 := Call1(__e, SymFn(symshen_4unlocked_2), V2287)


var ifres11382 Obj

if True == tmp11386 {
tmp11383 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp11383

tmp11384 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall6(__e, SymFn(symshen_4overbind), V2282, V2285, V2286, V2287, V2288, V2289)
panic("unreachable")
})

tmp11385 := Call5(__e, SymFn(symcall), V2283, V2286, V2287, V2288, tmp11384)


ifres11382 = tmp11385


} else {
ifres11382 = False


}

let__9555 := ifres11382
_ = let__9555

tmp11391 := GEq(__e, let__9555, False)

if True == tmp11391 {
tmp11389 := Call1(__e, SymFn(symshen_4unlocked_2), V2287)


if True == tmp11389 {
tmp11387 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp11387

return TailCall6(__e, SymFn(symis_b), V2284, V2285, V2286, V2287, V2288, V2289)


} else {
return False
}


} else {
return let__9555
}


panic("unreachable")
}())
}, 8)

tmp11392 := Call2(__e, ns2_1set, symshen_4findall_1h, tmp11381)


_ = tmp11392

tmp11393 := MakeNative6(func(__e *ControlFlow, V2297, V2298, V2299, V2300, V2301, V2302 Obj) Obj {
tmp11394 := Call2(__e, SymFn(symshen_4deref), V2297, V2299)


tmp11395 := Call2(__e, SymFn(symshen_4lazyderef), V2298, V2299)


tmp11396 := GCons(__e, tmp11394, tmp11395)

tmp11397 := Call3(__e, SymFn(symshen_4bindv), V2298, tmp11396, V2299)


_ = tmp11397

return False


panic("unreachable")
})

tmp11398 := Call2(__e, ns2_1set, symshen_4overbind, tmp11393)


_ = tmp11398

tmp11399 := MakeNative1(func(__e *ControlFlow, V2305 Obj) Obj {
tmp11403 := GEq(__e, sym_7, V2305)

if True == tmp11403 {
return PrimGuard2(__e, symset, PrimSet, symshen_4_doccurs_d, True)
} else {
tmp11401 := GEq(__e, sym_1, V2305)

if True == tmp11401 {
return PrimGuard2(__e, symset, PrimSet, symshen_4_doccurs_d, False)
} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("occurs-check expects a + or a -.\n"))
}


}


panic("unreachable")
})

return TailCall2(__e, ns2_1set, symoccurs_1check, tmp11399)




panic("unreachable")
})

