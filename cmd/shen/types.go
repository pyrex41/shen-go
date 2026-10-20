package main

import . "github.com/pyrex41/shen-go/kl"

var TypesMain = MakeNative(func(__e *ControlFlow) {
tmp18632 := MakeNative(func(__e *ControlFlow) {
V5982 := __e.Get(1)
_ = V5982
V5983 := __e.Get(2)
_ = V5983
tmp18633 := Call(__e, PrimFunc(symshen_4rectify_1type), V5983)


let__18603 := tmp18633
_ = let__18603

tmp18634 := MakeNative(func(__e *ControlFlow) {
Z5986 := __e.Get(1)
_ = Z5986
__e.Return(MakeNative(func(__e *ControlFlow) {
Z5987 := __e.Get(1)
_ = Z5987
__e.Return(MakeNative(func(__e *ControlFlow) {
Z5988 := __e.Get(1)
_ = Z5988
__e.Return(MakeNative(func(__e *ControlFlow) {
Z5989 := __e.Get(1)
_ = Z5989
tmp18635 := Call(__e, PrimFunc(symshen_4incinfs))


_ = tmp18635

tmp18636 := Call(__e, PrimFunc(symshen_4deref), V5982, Z5986)


tmp18637 := Call(__e, PrimFunc(symreceive), tmp18636)


tmp18638 := Call(__e, PrimFunc(symshen_4deref), let__18603, Z5986)


tmp18639 := Call(__e, PrimFunc(symreceive), tmp18638)


__e.TailApply(PrimFunc(symshen_4variancy), tmp18637, tmp18639, Z5986, Z5987, Z5988, Z5989)
return


}, 1))
return
}, 1))
return
}, 1))
return
}, 1)

tmp18640 := Call(__e, PrimFunc(symshen_4prolog_1vector))


tmp18641 := Call(__e, tmp18634, tmp18640)


tmp18642 := Call(__e, PrimFunc(symvector), MakeInteger(0))


tmp18643 := Call(__e, PrimFunc(sym_8v), MakeInteger(0), tmp18642)


tmp18644 := Call(__e, PrimFunc(sym_8v), True, tmp18643)


tmp18645 := Call(__e, tmp18641, tmp18644)


tmp18646 := Call(__e, tmp18645, MakeInteger(0))


tmp18647 := MakeNative(func(__e *ControlFlow) {
__e.Return(True)
return
}, 0)

tmp18648 := Call(__e, tmp18646, tmp18647)


let__18604 := tmp18648
_ = let__18604

tmp18649 := Call(__e, PrimFunc(symshen_4prolog_1abstraction), V5983)


tmp18650 := Call(__e, PrimFunc(symeval_1kl), tmp18649)


let__18605 := tmp18650
_ = let__18605

tmp18651 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symvalue) {
return PrimValue(symshen_4_dsigf_d)
}
__typedArg0 := symshen_4_dsigf_d
return Call(__e, PrimFunc(symvalue), __typedArg0)
})()

tmp18652 := Call(__e, PrimFunc(symshen_4assoc_1_6), V5982, let__18605, tmp18651)


tmp18653 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symset) {
return PrimSet(symshen_4_dsigf_d, tmp18652)
}
__typedArg0 := symshen_4_dsigf_d
__typedArg1 := tmp18652
return Call(__e, PrimFunc(symset), __typedArg0, __typedArg1)
})()

let__18606 := tmp18653
_ = let__18606

__e.Return(V5982)
return


}, 2)

tmp18654 := Call(__e, ns2_1set, symdeclare, tmp18632)


_ = tmp18654

tmp18655 := MakeNative(func(__e *ControlFlow) {
V5992 := __e.Get(1)
_ = V5992
V5993 := __e.Get(2)
_ = V5993
V5994 := __e.Get(3)
_ = V5994
V5995 := __e.Get(4)
_ = V5995
V5996 := __e.Get(5)
_ = V5996
V5997 := __e.Get(6)
_ = V5997
tmp18666 := Call(__e, PrimFunc(symshen_4unlocked_2), V5995)


if True == tmp18666 {
tmp18656 := Call(__e, PrimFunc(symshen_4newpv), V5994)


let__18607 := tmp18656
_ = let__18607

tmp18657 := Call(__e, PrimFunc(symshen_4newpv), V5994)


let__18608 := tmp18657
_ = let__18608

tmp18658 := Call(__e, PrimFunc(symshen_4incinfs))


_ = tmp18658

tmp18659 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(V5992, Nil)
}
__typedArg0 := V5992
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18660 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symfn, tmp18659)
}
__typedArg0 := symfn
__typedArg1 := tmp18659
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18661 := MakeNative(func(__e *ControlFlow) {
tmp18662 := MakeNative(func(__e *ControlFlow) {
__e.TailApply(PrimFunc(symshen_4variants_2), V5992, let__18608, V5993, V5994, V5995, V5996, V5997)
return
}, 0)

__e.TailApply(PrimFunc(symshen_4variancy_1signature), V5992, let__18607, let__18608, V5994, V5995, V5996, tmp18662)
return


}, 0)

tmp18663 := Call(__e, PrimFunc(symshen_4system_1S_1h), tmp18660, let__18607, Nil, V5994, V5995, V5996, tmp18661)


tmp18664 := Call(__e, PrimFunc(symshen_4gc), V5994, tmp18663)


__e.TailApply(PrimFunc(symshen_4gc), V5994, tmp18664)
return


} else {
__e.Return(False)
return
}


}, 6)

tmp18667 := Call(__e, ns2_1set, symshen_4variancy, tmp18655)


_ = tmp18667

tmp18668 := MakeNative(func(__e *ControlFlow) {
V6000 := __e.Get(1)
_ = V6000
V6001 := __e.Get(2)
_ = V6001
V6002 := __e.Get(3)
_ = V6002
V6003 := __e.Get(4)
_ = V6003
V6004 := __e.Get(5)
_ = V6004
V6005 := __e.Get(6)
_ = V6005
V6006 := __e.Get(7)
_ = V6006
let__18609 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_7) {
__typedN0, __typedOK0 := TypedFloat64(V6005)
__typedN1, __typedOK1 := TypedFloat64(MakeNumber(1))
if __typedOK0 && __typedOK1 && HasCanonicalPrimitiveBinding(sym_7) {
return TypedMaterializeNumber((__typedN0 + __typedN1))
}}
__typedArg0 := V6005
__typedArg1 := MakeInteger(1)
return Call(__e, PrimFunc(sym_7), __typedArg0, __typedArg1)
})()
_ = let__18609

tmp18717 := Call(__e, PrimFunc(symshen_4unlocked_2), V6004)


var ifres18670 Obj

if True == tmp18717 {
tmp18671 := Call(__e, PrimFunc(symshen_4lazyderef), V6002, V6003)


let__18611 := tmp18671
_ = let__18611

tmp18672 := MakeNative(func(__e *ControlFlow) {
Z6011 := __e.Get(1)
_ = Z6011
tmp18673 := Call(__e, PrimFunc(symshen_4incinfs))


_ = tmp18673

tmp18674 := MakeNative(func(__e *ControlFlow) {
tmp18675 := Call(__e, PrimFunc(symshen_4deref), V6000, V6003)


tmp18676 := Call(__e, PrimFunc(symarity), tmp18675)


tmp18677 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(tmp18676, MakeInteger(0))
}
__typedArg0 := tmp18676
__typedArg1 := MakeInteger(0)
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

tmp18678 := MakeNative(func(__e *ControlFlow) {
__e.TailApply(PrimFunc(symshen_4cut), V6003, V6004, let__18609, V6006)
return
}, 0)

__e.TailApply(PrimFunc(symwhen), tmp18677, V6003, V6004, let__18609, tmp18678)
return


}, 0)

__e.TailApply(PrimFunc(symis_b), V6001, Z6011, V6003, V6004, let__18609, tmp18674)
return


}, 1)

let__18612 := tmp18672
_ = let__18612

tmp18716 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(let__18611)
}
__typedArg0 := let__18611
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

var ifres18679 Obj

if True == tmp18716 {
tmp18680 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(let__18611)
}
__typedArg0 := let__18611
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

tmp18681 := Call(__e, PrimFunc(symshen_4lazyderef), tmp18680, V6003)


let__18613 := tmp18681
_ = let__18613

tmp18682 := MakeNative(func(__e *ControlFlow) {
tmp18683 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(let__18611)
}
__typedArg0 := let__18611
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18684 := Call(__e, PrimFunc(symshen_4lazyderef), tmp18683, V6003)


let__18615 := tmp18684
_ = let__18615

tmp18685 := MakeNative(func(__e *ControlFlow) {
Z6016 := __e.Get(1)
_ = Z6016
__e.TailApply(let__18612, Z6016)
return
}, 1)

let__18616 := tmp18685
_ = let__18616

tmp18701 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons_2) {
return PrimIsPair(let__18615)
}
__typedArg0 := let__18615
return Call(__e, PrimFunc(symcons_2), __typedArg0)
})()

if True == tmp18701 {
tmp18686 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symhd) {
return PrimHead(let__18615)
}
__typedArg0 := let__18615
return Call(__e, PrimFunc(symhd), __typedArg0)
})()

let__18617 := tmp18686
_ = let__18617

tmp18687 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symtl) {
return PrimTail(let__18615)
}
__typedArg0 := let__18615
return Call(__e, PrimFunc(symtl), __typedArg0)
})()

tmp18688 := Call(__e, PrimFunc(symshen_4lazyderef), tmp18687, V6003)


let__18618 := tmp18688
_ = let__18618

tmp18689 := MakeNative(func(__e *ControlFlow) {
__e.TailApply(let__18616, let__18617)
return
}, 0)

let__18619 := tmp18689
_ = let__18619

tmp18693 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(let__18618, Nil)
}
__typedArg0 := let__18618
__typedArg1 := Nil
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp18693 {
__e.TailApply(PrimFunc(symthaw), let__18619)
return
} else {
tmp18691 := Call(__e, PrimFunc(symshen_4pvar_2), let__18618)


if True == tmp18691 {
__e.TailApply(PrimFunc(symshen_4bind_b), let__18618, Nil, V6003, let__18619)
return
} else {
__e.Return(False)
return
}


}


} else {
tmp18699 := Call(__e, PrimFunc(symshen_4pvar_2), let__18615)


if True == tmp18699 {
tmp18694 := Call(__e, PrimFunc(symshen_4newpv), V6003)


let__18620 := tmp18694
_ = let__18620

tmp18695 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18620, Nil)
}
__typedArg0 := let__18620
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18696 := MakeNative(func(__e *ControlFlow) {
__e.TailApply(let__18616, let__18620)
return
}, 0)

tmp18697 := Call(__e, PrimFunc(symshen_4bind_b), let__18615, tmp18695, V6003, tmp18696)


__e.TailApply(PrimFunc(symshen_4gc), V6003, tmp18697)
return


} else {
__e.Return(False)
return
}


}


}, 0)

let__18614 := tmp18682
_ = let__18614

tmp18707 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(let__18613, sym_1_1_6)
}
__typedArg0 := let__18613
__typedArg1 := sym_1_1_6
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

var ifres18702 Obj

if True == tmp18707 {
tmp18703 := Call(__e, PrimFunc(symthaw), let__18614)


ifres18702 = tmp18703


} else {
tmp18706 := Call(__e, PrimFunc(symshen_4pvar_2), let__18613)


var ifres18704 Obj

if True == tmp18706 {
tmp18705 := Call(__e, PrimFunc(symshen_4bind_b), let__18613, sym_1_1_6, V6003, let__18614)


ifres18704 = tmp18705


} else {
ifres18704 = False


}

ifres18702 = ifres18704


}

ifres18679 = ifres18702


} else {
tmp18715 := Call(__e, PrimFunc(symshen_4pvar_2), let__18611)


var ifres18708 Obj

if True == tmp18715 {
tmp18709 := Call(__e, PrimFunc(symshen_4newpv), V6003)


let__18621 := tmp18709
_ = let__18621

tmp18710 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18621, Nil)
}
__typedArg0 := let__18621
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18711 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(sym_1_1_6, tmp18710)
}
__typedArg0 := sym_1_1_6
__typedArg1 := tmp18710
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18712 := MakeNative(func(__e *ControlFlow) {
__e.TailApply(let__18612, let__18621)
return
}, 0)

tmp18713 := Call(__e, PrimFunc(symshen_4bind_b), let__18611, tmp18711, V6003, tmp18712)


tmp18714 := Call(__e, PrimFunc(symshen_4gc), V6003, tmp18713)


ifres18708 = tmp18714


} else {
ifres18708 = False


}

ifres18679 = ifres18708


}

ifres18670 = ifres18679


} else {
ifres18670 = False


}

let__18610 := ifres18670
_ = let__18610

tmp18725 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(let__18610, False)
}
__typedArg0 := let__18610
__typedArg1 := False
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp18725 {
tmp18721 := Call(__e, PrimFunc(symshen_4unlocked_2), V6004)


var ifres18718 Obj

if True == tmp18721 {
tmp18719 := Call(__e, PrimFunc(symshen_4incinfs))


_ = tmp18719

tmp18720 := Call(__e, PrimFunc(symis_b), V6001, V6002, V6003, V6004, let__18609, V6006)


ifres18718 = tmp18720


} else {
ifres18718 = False


}

let__18622 := ifres18718
_ = let__18622

tmp18723 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(let__18622, False)
}
__typedArg0 := let__18622
__typedArg1 := False
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp18723 {
__e.TailApply(PrimFunc(symshen_4unlock), V6004, let__18609)
return
} else {
__e.Return(let__18622)
return
}


} else {
__e.Return(let__18610)
return
}


}, 7)

tmp18726 := Call(__e, ns2_1set, symshen_4variancy_1signature, tmp18668)


_ = tmp18726

tmp18727 := MakeNative(func(__e *ControlFlow) {
V6023 := __e.Get(1)
_ = V6023
V6024 := __e.Get(2)
_ = V6024
V6025 := __e.Get(3)
_ = V6025
V6026 := __e.Get(4)
_ = V6026
V6027 := __e.Get(5)
_ = V6027
V6028 := __e.Get(6)
_ = V6028
V6029 := __e.Get(7)
_ = V6029
tmp18731 := Call(__e, PrimFunc(symshen_4unlocked_2), V6027)


var ifres18728 Obj

if True == tmp18731 {
tmp18729 := Call(__e, PrimFunc(symshen_4incinfs))


_ = tmp18729

tmp18730 := Call(__e, PrimFunc(symis_b), V6024, V6025, V6026, V6027, V6028, V6029)


ifres18728 = tmp18730


} else {
ifres18728 = False


}

let__18623 := ifres18728
_ = let__18623

tmp18743 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_a) {
return PrimEqual(let__18623, False)
}
__typedArg0 := let__18623
__typedArg1 := False
return Call(__e, PrimFunc(sym_a), __typedArg0, __typedArg1)
})()

if True == tmp18743 {
tmp18741 := Call(__e, PrimFunc(symshen_4unlocked_2), V6027)


if True == tmp18741 {
tmp18732 := Call(__e, PrimFunc(symshen_4newpv), V6026)


let__18624 := tmp18732
_ = let__18624

tmp18733 := Call(__e, PrimFunc(symshen_4incinfs))


_ = tmp18733

tmp18734 := Call(__e, PrimFunc(symshen_4deref), V6023, V6026)


tmp18735 := Call(__e, PrimFunc(symshen_4app), tmp18734, MakeString(" may create errors\n"), symshen_4a)


tmp18736 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcn) {
__typedS0, __typedOK0 := TypedString(MakeString("warning: changing the type of "))
__typedS1, __typedOK1 := TypedString(tmp18735)
if __typedOK0 && __typedOK1 && HasCanonicalPrimitiveBinding(symcn) {
return TypedMaterializeString((__typedS0 + __typedS1))
}}
__typedArg0 := MakeString("warning: changing the type of ")
__typedArg1 := tmp18735
return Call(__e, PrimFunc(symcn), __typedArg0, __typedArg1)
})()

tmp18737 := Call(__e, PrimFunc(symstoutput))


tmp18738 := Call(__e, PrimFunc(sympr), tmp18736, tmp18737)


tmp18739 := Call(__e, PrimFunc(symis), let__18624, tmp18738, V6026, V6027, V6028, V6029)


__e.TailApply(PrimFunc(symshen_4gc), V6026, tmp18739)
return


} else {
__e.Return(False)
return
}


} else {
__e.Return(let__18623)
return
}


}, 7)

tmp18744 := Call(__e, ns2_1set, symshen_4variants_2, tmp18727)


_ = tmp18744

tmp18745 := MakeNative(func(__e *ControlFlow) {
V6032 := __e.Get(1)
_ = V6032
tmp18746 := Call(__e, PrimFunc(symgensym), symB)


let__18625 := tmp18746
_ = let__18625

tmp18747 := Call(__e, PrimFunc(symgensym), symL)


let__18626 := tmp18747
_ = let__18626

tmp18748 := Call(__e, PrimFunc(symgensym), symKey)


let__18627 := tmp18748
_ = let__18627

tmp18749 := Call(__e, PrimFunc(symgensym), symC)


let__18628 := tmp18749
_ = let__18628

tmp18750 := Call(__e, PrimFunc(symgensym), symV)


let__18629 := tmp18750
_ = let__18629

tmp18751 := Call(__e, PrimFunc(symshen_4extract_1vars), V6032)


let__18630 := tmp18751
_ = let__18630

tmp18752 := Call(__e, PrimFunc(symshen_4rcons__form), V6032)


tmp18753 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18628, Nil)
}
__typedArg0 := let__18628
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18754 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18627, tmp18753)
}
__typedArg0 := let__18627
__typedArg1 := tmp18753
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18755 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18626, tmp18754)
}
__typedArg0 := let__18626
__typedArg1 := tmp18754
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18756 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18625, tmp18755)
}
__typedArg0 := let__18625
__typedArg1 := tmp18755
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18757 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18752, tmp18756)
}
__typedArg0 := tmp18752
__typedArg1 := tmp18756
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18758 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18629, tmp18757)
}
__typedArg0 := let__18629
__typedArg1 := tmp18757
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18759 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symis_b, tmp18758)
}
__typedArg0 := symis_b
__typedArg1 := tmp18758
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18760 := Call(__e, PrimFunc(symshen_4stpart), let__18630, tmp18759, let__18625)


tmp18761 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18760, Nil)
}
__typedArg0 := tmp18760
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18762 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18628, tmp18761)
}
__typedArg0 := let__18628
__typedArg1 := tmp18761
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18763 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlambda, tmp18762)
}
__typedArg0 := symlambda
__typedArg1 := tmp18762
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18764 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18763, Nil)
}
__typedArg0 := tmp18763
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18765 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18627, tmp18764)
}
__typedArg0 := let__18627
__typedArg1 := tmp18764
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18766 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlambda, tmp18765)
}
__typedArg0 := symlambda
__typedArg1 := tmp18765
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18767 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18766, Nil)
}
__typedArg0 := tmp18766
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18768 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18626, tmp18767)
}
__typedArg0 := let__18626
__typedArg1 := tmp18767
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18769 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlambda, tmp18768)
}
__typedArg0 := symlambda
__typedArg1 := tmp18768
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18770 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18769, Nil)
}
__typedArg0 := tmp18769
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18771 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18625, tmp18770)
}
__typedArg0 := let__18625
__typedArg1 := tmp18770
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18772 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlambda, tmp18771)
}
__typedArg0 := symlambda
__typedArg1 := tmp18771
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18773 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(tmp18772, Nil)
}
__typedArg0 := tmp18772
__typedArg1 := Nil
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

tmp18774 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(let__18629, tmp18773)
}
__typedArg0 := let__18629
__typedArg1 := tmp18773
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})()

__e.Return((func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(symlambda, tmp18774)
}
__typedArg0 := symlambda
__typedArg1 := tmp18774
return Call(__e, PrimFunc(symcons), __typedArg0, __typedArg1)
})())
return


}, 1)

tmp18775 := Call(__e, ns2_1set, symshen_4prolog_1abstraction, tmp18745)


_ = tmp18775

tmp18776 := MakeNative(func(__e *ControlFlow) {
V6039 := __e.Get(1)
_ = V6039
tmp18777 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symvalue) {
return PrimValue(symshen_4_ddemodulation_1function_d)
}
__typedArg0 := symshen_4_ddemodulation_1function_d
return Call(__e, PrimFunc(symvalue), __typedArg0)
})()

let__18631 := tmp18777
_ = let__18631

__e.TailApply(let__18631, V6039)
return


}, 1)

__e.TailApply(ns2_1set, symshen_4demod, tmp18776)
return




}, 0)

