//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var YaccMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp16687 := MakeNative2(func(__e *ControlFlow, V112, V113 Obj) Obj {
tmp16688 := Call1(__e, V112, V113)


let__16549 := tmp16688
_ = let__16549

tmp16695 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16549)


if True == tmp16695 {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("parse failure\n"))
} else {
tmp16693 := Call1(__e, SymFn(symshen_4partial_1parse_1failure_2), let__16549)


if True == tmp16693 {
tmp16689 := Call1(__e, SymFn(symshen_4in_1_6), let__16549)


tmp16690 := PrimGuard2(__e, symset, PrimSet, symshen_4_dresidue_d, tmp16689)

_ = tmp16690

tmp16691 := GValue(__e, symshen_4_dresidue_d)

return TailCall1(__e, SymFn(symshen_4raise_1syntax_1error), tmp16691)


} else {
return TailCall1(__e, SymFn(symshen_4_5_1out), let__16549)
}


}


panic("unreachable")
})

tmp16696 := Call2(__e, ns2_1set, symcompile, tmp16687)


_ = tmp16696

tmp16697 := MakeNative1(func(__e *ControlFlow, V115 Obj) Obj {
tmp16698 := GValue(__e, sym_dmaximum_1print_1sequence_1size_d)

tmp16699 := Call3(__e, SymFn(symshen_4syntax_1error_1message), tmp16698, MakeInteger(0), V115)


tmp16701 := Call1(__e, SymFn(symshen_4proc_1nl), PrimGuard2(__e, symcn, PrimStringConcat, MakeString("syntax error here: "), tmp16699))


return PrimGuard1(__e, symsimple_1error, PrimSimpleError, tmp16701)


panic("unreachable")
})

tmp16702 := Call2(__e, ns2_1set, symshen_4raise_1syntax_1error, tmp16697)


_ = tmp16702

tmp16703 := MakeNative3(func(__e *ControlFlow, V123, V124, V125 Obj) Obj {
tmp16714 := GEq(__e, Nil, V125)

if True == tmp16714 {
return MakeString("\n")
} else {
tmp16712 := GEq(__e, V123, V124)

if True == tmp16712 {
return MakeString("...etc \n")
} else {
tmp16710 := GConsP(__e, V125)

if True == tmp16710 {
tmp16704 := GHd(__e, V125)

tmp16705 := Call3(__e, SymFn(symshen_4app), tmp16704, MakeString(" "), symshen_4s)


tmp16706 := GAdd(__e, V124, MakeInteger(1))

tmp16707 := GTl(__e, V125)

tmp16708 := Call3(__e, SymFn(symshen_4syntax_1error_1message), V123, tmp16706, tmp16707)


return PrimGuard2(__e, symcn, PrimStringConcat, tmp16705, tmp16708)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4syntax_1error_1message)
}


}


}


panic("unreachable")
})

tmp16715 := Call2(__e, ns2_1set, symshen_4syntax_1error_1message, tmp16703)


_ = tmp16715

tmp16716 := MakeNative1(func(__e *ControlFlow, V126 Obj) Obj {
tmp16717 := Call0(__e, SymFn(symfail))


return GEq(__e, V126, tmp16717)


panic("unreachable")
})

tmp16718 := Call2(__e, ns2_1set, symshen_4parse_1failure_2, tmp16716)


_ = tmp16718

tmp16719 := MakeNative1(func(__e *ControlFlow, V127 Obj) Obj {
tmp16720 := Call1(__e, SymFn(symshen_4in_1_6), V127)


return GConsP(__e, tmp16720)


panic("unreachable")
})

tmp16721 := Call2(__e, ns2_1set, symshen_4partial_1parse_1failure_2, tmp16719)


_ = tmp16721

tmp16722 := MakeNative1(func(__e *ControlFlow, V130 Obj) Obj {
tmp16733 := GConsP(__e, V130)

var ifres16726 Obj

if True == tmp16733 {
tmp16731 := GTl(__e, V130)

tmp16732 := GConsP(__e, tmp16731)

var ifres16727 Obj

if True == tmp16732 {
tmp16728 := GTl(__e, V130)

tmp16729 := GTl(__e, tmp16728)

tmp16730 := GEq(__e, Nil, tmp16729)

ifres16727 = tmp16730


} else {
ifres16727 = False


}

ifres16726 = ifres16727


} else {
ifres16726 = False


}

if True == ifres16726 {
tmp16723 := GTl(__e, V130)

return GHd(__e, tmp16723)


} else {
tmp16724 := Call3(__e, SymFn(symshen_4app), V130, MakeString(" is not a YACC stream\n"), symshen_4s)


return PrimGuard1(__e, symsimple_1error, PrimSimpleError, tmp16724)


}


panic("unreachable")
})

tmp16734 := Call2(__e, ns2_1set, symshen_4objectcode, tmp16722)


_ = tmp16734

tmp16735 := MakeNative1(func(__e *ControlFlow, V131 Obj) Obj {
tmp16736 := MakeNative1(func(__e *ControlFlow, Z132 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4_5yacc_6), Z132)
panic("unreachable")
})

return TailCall2(__e, SymFn(symcompile), tmp16736, V131)


panic("unreachable")
})

tmp16737 := Call2(__e, ns2_1set, symshen_4yacc_1_6shen, tmp16735)


_ = tmp16737

tmp16738 := MakeNative1(func(__e *ControlFlow, V133 Obj) Obj {
tmp16765 := GConsP(__e, V133)

var ifres16739 Obj

if True == tmp16765 {
tmp16740 := Call1(__e, SymFn(symhead), V133)


let__16551 := tmp16740
_ = let__16551

tmp16741 := Call1(__e, SymFn(symtail), V133)


let__16552 := tmp16741
_ = let__16552

tmp16742 := Call1(__e, SymFn(symshen_4_5yaccsig_6), let__16552)


let__16553 := tmp16742
_ = let__16553

tmp16763 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16553)


var ifres16743 Obj

if True == tmp16763 {
tmp16744 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16743 = tmp16744


} else {
tmp16745 := Call1(__e, SymFn(symshen_4_5_1out), let__16553)


let__16554 := tmp16745
_ = let__16554

tmp16746 := Call1(__e, SymFn(symshen_4in_1_6), let__16553)


let__16555 := tmp16746
_ = let__16555

tmp16747 := Call1(__e, SymFn(symshen_4_5c_1rules_6), let__16555)


let__16556 := tmp16747
_ = let__16556

tmp16762 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16556)


var ifres16748 Obj

if True == tmp16762 {
tmp16749 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16748 = tmp16749


} else {
tmp16750 := Call1(__e, SymFn(symshen_4_5_1out), let__16556)


let__16557 := tmp16750
_ = let__16557

tmp16751 := Call1(__e, SymFn(symshen_4in_1_6), let__16556)


let__16558 := tmp16751
_ = let__16558

tmp16752 := Call1(__e, SymFn(symgensym), symS)


let__16559 := tmp16752
_ = let__16559

tmp16753 := GCons(__e, let__16551, Nil)

tmp16754 := GCons(__e, symdefine, tmp16753)

tmp16755 := Call3(__e, SymFn(symshen_4c_1rules_1_6shen), let__16554, let__16559, let__16557)


tmp16756 := GCons(__e, tmp16755, Nil)

tmp16757 := GCons(__e, sym_1_6, tmp16756)

tmp16758 := GCons(__e, let__16559, tmp16757)

tmp16759 := Call2(__e, SymFn(symappend), let__16554, tmp16758)


tmp16760 := Call2(__e, SymFn(symappend), tmp16754, tmp16759)


let__16560 := tmp16760
_ = let__16560

tmp16761 := Call2(__e, SymFn(symshen_4comb), let__16558, let__16560)


ifres16748 = tmp16761


}

ifres16743 = ifres16748


}

ifres16739 = ifres16743


} else {
tmp16764 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16739 = tmp16764


}

let__16550 := ifres16739
_ = let__16550

tmp16767 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16550)


if True == tmp16767 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16550
}


panic("unreachable")
})

tmp16768 := Call2(__e, ns2_1set, symshen_4_5yacc_6, tmp16738)


_ = tmp16768

tmp16769 := MakeNative1(func(__e *ControlFlow, V145 Obj) Obj {
tmp16825 := GConsP(__e, V145)

var ifres16770 Obj

if True == tmp16825 {
tmp16771 := Call1(__e, SymFn(symhead), V145)


let__16562 := tmp16771
_ = let__16562

tmp16772 := Call1(__e, SymFn(symtail), V145)


let__16563 := tmp16772
_ = let__16563

tmp16823 := Call1(__e, SymFn(symshen_4ccons_2), let__16563)


var ifres16773 Obj

if True == tmp16823 {
tmp16774 := Call1(__e, SymFn(symhead), let__16563)


let__16564 := tmp16774
_ = let__16564

tmp16775 := Call1(__e, SymFn(symtail), let__16563)


let__16565 := tmp16775
_ = let__16565

tmp16821 := Call2(__e, SymFn(symshen_4hds_a_2), let__16564, symlist)


var ifres16776 Obj

if True == tmp16821 {
tmp16777 := Call1(__e, SymFn(symtail), let__16564)


let__16566 := tmp16777
_ = let__16566

tmp16819 := GConsP(__e, let__16566)

var ifres16778 Obj

if True == tmp16819 {
tmp16779 := Call1(__e, SymFn(symhead), let__16566)


let__16567 := tmp16779
_ = let__16567

tmp16780 := Call1(__e, SymFn(symtail), let__16566)


let__16568 := tmp16780
_ = let__16568

tmp16781 := Call1(__e, SymFn(sym_5end_6), let__16568)


let__16569 := tmp16781
_ = let__16569

tmp16817 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16569)


var ifres16782 Obj

if True == tmp16817 {
tmp16783 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16782 = tmp16783


} else {
tmp16784 := Call1(__e, SymFn(symshen_4in_1_6), let__16569)


let__16570 := tmp16784
_ = let__16570

tmp16816 := Call2(__e, SymFn(symshen_4hds_a_2), let__16565, sym_a_a_6)


var ifres16785 Obj

if True == tmp16816 {
tmp16786 := Call1(__e, SymFn(symtail), let__16565)


let__16571 := tmp16786
_ = let__16571

tmp16814 := GConsP(__e, let__16571)

var ifres16787 Obj

if True == tmp16814 {
tmp16788 := Call1(__e, SymFn(symhead), let__16571)


let__16572 := tmp16788
_ = let__16572

tmp16789 := Call1(__e, SymFn(symtail), let__16571)


let__16573 := tmp16789
_ = let__16573

tmp16812 := GConsP(__e, let__16573)

var ifres16790 Obj

if True == tmp16812 {
tmp16791 := Call1(__e, SymFn(symhead), let__16573)


let__16574 := tmp16791
_ = let__16574

tmp16792 := Call1(__e, SymFn(symtail), let__16573)


let__16575 := tmp16792
_ = let__16575

tmp16810 := GEq(__e, sym_i, let__16562)

var ifres16808 Obj

if True == tmp16810 {
tmp16809 := GEq(__e, sym_j, let__16574)

ifres16808 = tmp16809


} else {
ifres16808 = False


}

var ifres16793 Obj

if True == ifres16808 {
tmp16794 := GCons(__e, let__16567, Nil)

tmp16795 := GCons(__e, symlist, tmp16794)

tmp16796 := GCons(__e, let__16567, Nil)

tmp16797 := GCons(__e, symlist, tmp16796)

tmp16798 := GCons(__e, let__16572, Nil)

tmp16799 := GCons(__e, tmp16797, tmp16798)

tmp16800 := GCons(__e, symstr, tmp16799)

tmp16801 := GCons(__e, sym_j, Nil)

tmp16802 := GCons(__e, tmp16800, tmp16801)

tmp16803 := GCons(__e, sym_1_1_6, tmp16802)

tmp16804 := GCons(__e, tmp16795, tmp16803)

tmp16805 := GCons(__e, sym_i, tmp16804)

tmp16806 := Call2(__e, SymFn(symshen_4comb), let__16575, tmp16805)


ifres16793 = tmp16806


} else {
tmp16807 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16793 = tmp16807


}

ifres16790 = ifres16793


} else {
tmp16811 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16790 = tmp16811


}

ifres16787 = ifres16790


} else {
tmp16813 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16787 = tmp16813


}

ifres16785 = ifres16787


} else {
tmp16815 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16785 = tmp16815


}

ifres16782 = ifres16785


}

ifres16778 = ifres16782


} else {
tmp16818 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16778 = tmp16818


}

ifres16776 = ifres16778


} else {
tmp16820 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16776 = tmp16820


}

ifres16773 = ifres16776


} else {
tmp16822 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16773 = tmp16822


}

ifres16770 = ifres16773


} else {
tmp16824 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16770 = tmp16824


}

let__16561 := ifres16770
_ = let__16561

tmp16835 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16561)


if True == tmp16835 {
tmp16826 := Call1(__e, SymFn(sym_5e_6), V145)


let__16577 := tmp16826
_ = let__16577

tmp16831 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16577)


var ifres16827 Obj

if True == tmp16831 {
tmp16828 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16827 = tmp16828


} else {
tmp16829 := Call1(__e, SymFn(symshen_4in_1_6), let__16577)


let__16578 := tmp16829
_ = let__16578

tmp16830 := Call2(__e, SymFn(symshen_4comb), let__16578, Nil)


ifres16827 = tmp16830


}

let__16576 := ifres16827
_ = let__16576

tmp16833 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16576)


if True == tmp16833 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16576
}


} else {
return let__16561
}


panic("unreachable")
})

tmp16836 := Call2(__e, ns2_1set, symshen_4_5yaccsig_6, tmp16769)


_ = tmp16836

tmp16837 := MakeNative1(func(__e *ControlFlow, V164 Obj) Obj {
tmp16838 := Call1(__e, SymFn(symshen_4_5c_1rule_6), V164)


let__16580 := tmp16838
_ = let__16580

tmp16851 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16580)


var ifres16839 Obj

if True == tmp16851 {
tmp16840 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16839 = tmp16840


} else {
tmp16841 := Call1(__e, SymFn(symshen_4_5_1out), let__16580)


let__16581 := tmp16841
_ = let__16581

tmp16842 := Call1(__e, SymFn(symshen_4in_1_6), let__16580)


let__16582 := tmp16842
_ = let__16582

tmp16843 := Call1(__e, SymFn(symshen_4_5c_1rules_6), let__16582)


let__16583 := tmp16843
_ = let__16583

tmp16850 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16583)


var ifres16844 Obj

if True == tmp16850 {
tmp16845 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16844 = tmp16845


} else {
tmp16846 := Call1(__e, SymFn(symshen_4_5_1out), let__16583)


let__16584 := tmp16846
_ = let__16584

tmp16847 := Call1(__e, SymFn(symshen_4in_1_6), let__16583)


let__16585 := tmp16847
_ = let__16585

tmp16848 := GCons(__e, let__16581, let__16584)

tmp16849 := Call2(__e, SymFn(symshen_4comb), let__16585, tmp16848)


ifres16844 = tmp16849


}

ifres16839 = ifres16844


}

let__16579 := ifres16839
_ = let__16579

tmp16867 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16579)


if True == tmp16867 {
tmp16852 := Call1(__e, SymFn(sym_5_b_6), V164)


let__16587 := tmp16852
_ = let__16587

tmp16863 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16587)


var ifres16853 Obj

if True == tmp16863 {
tmp16854 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16853 = tmp16854


} else {
tmp16855 := Call1(__e, SymFn(symshen_4_5_1out), let__16587)


let__16588 := tmp16855
_ = let__16588

tmp16856 := Call1(__e, SymFn(symshen_4in_1_6), let__16587)


let__16589 := tmp16856
_ = let__16589

tmp16861 := Call1(__e, SymFn(symempty_2), let__16588)


var ifres16857 Obj

if True == tmp16861 {
ifres16857 = Nil


} else {
tmp16858 := Call3(__e, SymFn(symshen_4app), let__16588, MakeString("\n ..."), symshen_4r)


tmp16860 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("YACC syntax error here:\n "), tmp16858))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("YACC syntax error here:\n "), tmp16858)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()

ifres16857 = tmp16860


}

tmp16862 := Call2(__e, SymFn(symshen_4comb), let__16589, ifres16857)


ifres16853 = tmp16862


}

let__16586 := ifres16853
_ = let__16586

tmp16865 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16586)


if True == tmp16865 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16586
}


} else {
return let__16579
}


panic("unreachable")
})

tmp16868 := Call2(__e, ns2_1set, symshen_4_5c_1rules_6, tmp16837)


_ = tmp16868

tmp16869 := MakeNative1(func(__e *ControlFlow, V176 Obj) Obj {
tmp16870 := Call1(__e, SymFn(symshen_4_5syntax_6), V176)


let__16591 := tmp16870
_ = let__16591

tmp16889 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16591)


var ifres16871 Obj

if True == tmp16889 {
tmp16872 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16871 = tmp16872


} else {
tmp16873 := Call1(__e, SymFn(symshen_4_5_1out), let__16591)


let__16592 := tmp16873
_ = let__16592

tmp16874 := Call1(__e, SymFn(symshen_4in_1_6), let__16591)


let__16593 := tmp16874
_ = let__16593

tmp16875 := Call1(__e, SymFn(symshen_4_5semantics_6), let__16593)


let__16594 := tmp16875
_ = let__16594

tmp16888 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16594)


var ifres16876 Obj

if True == tmp16888 {
tmp16877 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16876 = tmp16877


} else {
tmp16878 := Call1(__e, SymFn(symshen_4_5_1out), let__16594)


let__16595 := tmp16878
_ = let__16595

tmp16879 := Call1(__e, SymFn(symshen_4in_1_6), let__16594)


let__16596 := tmp16879
_ = let__16596

tmp16880 := Call1(__e, SymFn(symshen_4_5sc_6), let__16596)


let__16597 := tmp16880
_ = let__16597

tmp16887 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16597)


var ifres16881 Obj

if True == tmp16887 {
tmp16882 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16881 = tmp16882


} else {
tmp16883 := Call1(__e, SymFn(symshen_4in_1_6), let__16597)


let__16598 := tmp16883
_ = let__16598

tmp16884 := GCons(__e, let__16595, Nil)

tmp16885 := GCons(__e, let__16592, tmp16884)

tmp16886 := Call2(__e, SymFn(symshen_4comb), let__16598, tmp16885)


ifres16881 = tmp16886


}

ifres16876 = ifres16881


}

ifres16871 = ifres16876


}

let__16590 := ifres16871
_ = let__16590

tmp16908 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16590)


if True == tmp16908 {
tmp16890 := Call1(__e, SymFn(symshen_4_5syntax_6), V176)


let__16600 := tmp16890
_ = let__16600

tmp16904 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16600)


var ifres16891 Obj

if True == tmp16904 {
tmp16892 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16891 = tmp16892


} else {
tmp16893 := Call1(__e, SymFn(symshen_4_5_1out), let__16600)


let__16601 := tmp16893
_ = let__16601

tmp16894 := Call1(__e, SymFn(symshen_4in_1_6), let__16600)


let__16602 := tmp16894
_ = let__16602

tmp16895 := Call1(__e, SymFn(symshen_4_5sc_6), let__16602)


let__16603 := tmp16895
_ = let__16603

tmp16903 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16603)


var ifres16896 Obj

if True == tmp16903 {
tmp16897 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16896 = tmp16897


} else {
tmp16898 := Call1(__e, SymFn(symshen_4in_1_6), let__16603)


let__16604 := tmp16898
_ = let__16604

tmp16899 := Call1(__e, SymFn(symshen_4autocomplete), let__16601)


tmp16900 := GCons(__e, tmp16899, Nil)

tmp16901 := GCons(__e, let__16601, tmp16900)

tmp16902 := Call2(__e, SymFn(symshen_4comb), let__16604, tmp16901)


ifres16896 = tmp16902


}

ifres16891 = ifres16896


}

let__16599 := ifres16891
_ = let__16599

tmp16906 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16599)


if True == tmp16906 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16599
}


} else {
return let__16590
}


panic("unreachable")
})

tmp16909 := Call2(__e, ns2_1set, symshen_4_5c_1rule_6, tmp16869)


_ = tmp16909

tmp16910 := MakeNative1(func(__e *ControlFlow, V192 Obj) Obj {
tmp16936 := GConsP(__e, V192)

var ifres16930 Obj

if True == tmp16936 {
tmp16934 := GTl(__e, V192)

tmp16935 := GEq(__e, Nil, tmp16934)

var ifres16931 Obj

if True == tmp16935 {
tmp16932 := GHd(__e, V192)

tmp16933 := Call1(__e, SymFn(symshen_4non_1terminal_2), tmp16932)


ifres16931 = tmp16933


} else {
ifres16931 = False


}

ifres16930 = ifres16931


} else {
ifres16930 = False


}

if True == ifres16930 {
return GHd(__e, V192)
} else {
tmp16928 := GConsP(__e, V192)

var ifres16925 Obj

if True == tmp16928 {
tmp16926 := GHd(__e, V192)

tmp16927 := Call1(__e, SymFn(symshen_4non_1terminal_2), tmp16926)


ifres16925 = tmp16927


} else {
ifres16925 = False


}

if True == ifres16925 {
tmp16911 := GHd(__e, V192)

tmp16912 := GTl(__e, V192)

tmp16913 := Call1(__e, SymFn(symshen_4autocomplete), tmp16912)


tmp16914 := GCons(__e, tmp16913, Nil)

tmp16915 := GCons(__e, tmp16911, tmp16914)

return GCons(__e, symappend, tmp16915)


} else {
tmp16923 := GConsP(__e, V192)

if True == tmp16923 {
tmp16916 := GHd(__e, V192)

tmp16917 := Call1(__e, SymFn(symshen_4autocomplete), tmp16916)


tmp16918 := GTl(__e, V192)

tmp16919 := Call1(__e, SymFn(symshen_4autocomplete), tmp16918)


tmp16920 := GCons(__e, tmp16919, Nil)

tmp16921 := GCons(__e, tmp16917, tmp16920)

return GCons(__e, symcons, tmp16921)


} else {
return V192
}


}


}


panic("unreachable")
})

tmp16937 := Call2(__e, ns2_1set, symshen_4autocomplete, tmp16910)


_ = tmp16937

tmp16938 := MakeNative1(func(__e *ControlFlow, V193 Obj) Obj {
tmp16942 := PrimGuard1(__e, symsymbol_2, PrimIsSymbol, V193)

if True == tmp16942 {
tmp16939 := Call1(__e, SymFn(symexplode), V193)


let__16605 := tmp16939
_ = let__16605

tmp16940 := MakeNative1(func(__e *ControlFlow, Z195 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4_5non_1terminal_2_6), Z195)
panic("unreachable")
})

return TailCall2(__e, SymFn(symcompile), tmp16940, let__16605)


} else {
return False
}


panic("unreachable")
})

tmp16943 := Call2(__e, ns2_1set, symshen_4non_1terminal_2, tmp16938)


_ = tmp16943

tmp16944 := MakeNative1(func(__e *ControlFlow, V196 Obj) Obj {
tmp16945 := Call1(__e, SymFn(symshen_4_5packagenames_6), V196)


let__16607 := tmp16945
_ = let__16607

tmp16955 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16607)


var ifres16946 Obj

if True == tmp16955 {
tmp16947 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16946 = tmp16947


} else {
tmp16948 := Call1(__e, SymFn(symshen_4in_1_6), let__16607)


let__16608 := tmp16948
_ = let__16608

tmp16949 := Call1(__e, SymFn(symshen_4_5non_1terminal_1name_6), let__16608)


let__16609 := tmp16949
_ = let__16609

tmp16954 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16609)


var ifres16950 Obj

if True == tmp16954 {
tmp16951 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16950 = tmp16951


} else {
tmp16952 := Call1(__e, SymFn(symshen_4in_1_6), let__16609)


let__16610 := tmp16952
_ = let__16610

tmp16953 := Call2(__e, SymFn(symshen_4comb), let__16610, True)


ifres16950 = tmp16953


}

ifres16946 = ifres16950


}

let__16606 := ifres16946
_ = let__16606

tmp16973 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16606)


if True == tmp16973 {
tmp16956 := Call1(__e, SymFn(symshen_4_5non_1terminal_1name_6), V196)


let__16612 := tmp16956
_ = let__16612

tmp16961 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16612)


var ifres16957 Obj

if True == tmp16961 {
tmp16958 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16957 = tmp16958


} else {
tmp16959 := Call1(__e, SymFn(symshen_4in_1_6), let__16612)


let__16613 := tmp16959
_ = let__16613

tmp16960 := Call2(__e, SymFn(symshen_4comb), let__16613, True)


ifres16957 = tmp16960


}

let__16611 := ifres16957
_ = let__16611

tmp16971 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16611)


if True == tmp16971 {
tmp16962 := Call1(__e, SymFn(sym_5_b_6), V196)


let__16615 := tmp16962
_ = let__16615

tmp16967 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16615)


var ifres16963 Obj

if True == tmp16967 {
tmp16964 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16963 = tmp16964


} else {
tmp16965 := Call1(__e, SymFn(symshen_4in_1_6), let__16615)


let__16616 := tmp16965
_ = let__16616

tmp16966 := Call2(__e, SymFn(symshen_4comb), let__16616, False)


ifres16963 = tmp16966


}

let__16614 := ifres16963
_ = let__16614

tmp16969 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16614)


if True == tmp16969 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16614
}


} else {
return let__16611
}


} else {
return let__16606
}


panic("unreachable")
})

tmp16974 := Call2(__e, ns2_1set, symshen_4_5non_1terminal_2_6, tmp16944)


_ = tmp16974

tmp16975 := MakeNative1(func(__e *ControlFlow, V208 Obj) Obj {
tmp16976 := Call1(__e, SymFn(symshen_4_5packagename_6), V208)


let__16618 := tmp16976
_ = let__16618

tmp16990 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16618)


var ifres16977 Obj

if True == tmp16990 {
tmp16978 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16977 = tmp16978


} else {
tmp16979 := Call1(__e, SymFn(symshen_4in_1_6), let__16618)


let__16619 := tmp16979
_ = let__16619

tmp16989 := Call2(__e, SymFn(symshen_4hds_a_2), let__16619, MakeString("."))


var ifres16980 Obj

if True == tmp16989 {
tmp16981 := Call1(__e, SymFn(symtail), let__16619)


let__16620 := tmp16981
_ = let__16620

tmp16982 := Call1(__e, SymFn(symshen_4_5packagenames_6), let__16620)


let__16621 := tmp16982
_ = let__16621

tmp16987 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16621)


var ifres16983 Obj

if True == tmp16987 {
tmp16984 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16983 = tmp16984


} else {
tmp16985 := Call1(__e, SymFn(symshen_4in_1_6), let__16621)


let__16622 := tmp16985
_ = let__16622

tmp16986 := Call2(__e, SymFn(symshen_4comb), let__16622, symshen_4skip)


ifres16983 = tmp16986


}

ifres16980 = ifres16983


} else {
tmp16988 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16980 = tmp16988


}

ifres16977 = ifres16980


}

let__16617 := ifres16977
_ = let__16617

tmp17004 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16617)


if True == tmp17004 {
tmp16991 := Call1(__e, SymFn(symshen_4_5packagename_6), V208)


let__16624 := tmp16991
_ = let__16624

tmp17000 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16624)


var ifres16992 Obj

if True == tmp17000 {
tmp16993 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16992 = tmp16993


} else {
tmp16994 := Call1(__e, SymFn(symshen_4in_1_6), let__16624)


let__16625 := tmp16994
_ = let__16625

tmp16999 := Call2(__e, SymFn(symshen_4hds_a_2), let__16625, MakeString("."))


var ifres16995 Obj

if True == tmp16999 {
tmp16996 := Call1(__e, SymFn(symtail), let__16625)


let__16626 := tmp16996
_ = let__16626

tmp16997 := Call2(__e, SymFn(symshen_4comb), let__16626, symshen_4skip)


ifres16995 = tmp16997


} else {
tmp16998 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres16995 = tmp16998


}

ifres16992 = ifres16995


}

let__16623 := ifres16992
_ = let__16623

tmp17002 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16623)


if True == tmp17002 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16623
}


} else {
return let__16617
}


panic("unreachable")
})

tmp17005 := Call2(__e, ns2_1set, symshen_4_5packagenames_6, tmp16975)


_ = tmp17005

tmp17006 := MakeNative1(func(__e *ControlFlow, V219 Obj) Obj {
tmp17007 := Call1(__e, SymFn(symshen_4_5packagechar_6), V219)


let__16628 := tmp17007
_ = let__16628

tmp17017 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16628)


var ifres17008 Obj

if True == tmp17017 {
tmp17009 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17008 = tmp17009


} else {
tmp17010 := Call1(__e, SymFn(symshen_4in_1_6), let__16628)


let__16629 := tmp17010
_ = let__16629

tmp17011 := Call1(__e, SymFn(symshen_4_5packagename_6), let__16629)


let__16630 := tmp17011
_ = let__16630

tmp17016 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16630)


var ifres17012 Obj

if True == tmp17016 {
tmp17013 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17012 = tmp17013


} else {
tmp17014 := Call1(__e, SymFn(symshen_4in_1_6), let__16630)


let__16631 := tmp17014
_ = let__16631

tmp17015 := Call2(__e, SymFn(symshen_4comb), let__16631, symshen_4skip)


ifres17012 = tmp17015


}

ifres17008 = ifres17012


}

let__16627 := ifres17008
_ = let__16627

tmp17027 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16627)


if True == tmp17027 {
tmp17018 := Call1(__e, SymFn(sym_5e_6), V219)


let__16633 := tmp17018
_ = let__16633

tmp17023 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16633)


var ifres17019 Obj

if True == tmp17023 {
tmp17020 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17019 = tmp17020


} else {
tmp17021 := Call1(__e, SymFn(symshen_4in_1_6), let__16633)


let__16634 := tmp17021
_ = let__16634

tmp17022 := Call2(__e, SymFn(symshen_4comb), let__16634, symshen_4skip)


ifres17019 = tmp17022


}

let__16632 := ifres17019
_ = let__16632

tmp17025 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16632)


if True == tmp17025 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16632
}


} else {
return let__16627
}


panic("unreachable")
})

tmp17028 := Call2(__e, ns2_1set, symshen_4_5packagename_6, tmp17006)


_ = tmp17028

tmp17029 := MakeNative1(func(__e *ControlFlow, V228 Obj) Obj {
tmp17039 := GConsP(__e, V228)

var ifres17030 Obj

if True == tmp17039 {
tmp17031 := Call1(__e, SymFn(symhead), V228)


let__16636 := tmp17031
_ = let__16636

tmp17032 := Call1(__e, SymFn(symtail), V228)


let__16637 := tmp17032
_ = let__16637

tmp17036 := GEq(__e, let__16636, MakeString("."))

tmp17037 := GNot(__e, tmp17036)

var ifres17033 Obj

if True == tmp17037 {
tmp17034 := Call2(__e, SymFn(symshen_4comb), let__16637, symshen_4skip)


ifres17033 = tmp17034


} else {
tmp17035 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17033 = tmp17035


}

ifres17030 = ifres17033


} else {
tmp17038 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17030 = tmp17038


}

let__16635 := ifres17030
_ = let__16635

tmp17041 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16635)


if True == tmp17041 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16635
}


panic("unreachable")
})

tmp17042 := Call2(__e, ns2_1set, symshen_4_5packagechar_6, tmp17029)


_ = tmp17042

tmp17043 := MakeNative1(func(__e *ControlFlow, V232 Obj) Obj {
tmp17061 := Call2(__e, SymFn(symshen_4hds_a_2), V232, MakeString("<"))


var ifres17044 Obj

if True == tmp17061 {
tmp17045 := Call1(__e, SymFn(symtail), V232)


let__16639 := tmp17045
_ = let__16639

tmp17046 := Call1(__e, SymFn(sym_5_b_6), let__16639)


let__16640 := tmp17046
_ = let__16640

tmp17059 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16640)


var ifres17047 Obj

if True == tmp17059 {
tmp17048 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17047 = tmp17048


} else {
tmp17049 := Call1(__e, SymFn(symshen_4_5_1out), let__16640)


let__16641 := tmp17049
_ = let__16641

tmp17050 := Call1(__e, SymFn(symshen_4in_1_6), let__16640)


let__16642 := tmp17050
_ = let__16642

tmp17054 := Call1(__e, SymFn(symreverse), let__16641)


let__16643 := tmp17054
_ = let__16643

tmp17058 := GConsP(__e, let__16643)

var ifres17055 Obj

if True == tmp17058 {
tmp17056 := GHd(__e, let__16643)

tmp17057 := GEq(__e, tmp17056, MakeString(">"))

ifres17055 = tmp17057


} else {
ifres17055 = False


}

var ifres17051 Obj

if True == ifres17055 {
tmp17052 := Call2(__e, SymFn(symshen_4comb), let__16642, symshen_4skip)


ifres17051 = tmp17052


} else {
tmp17053 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17051 = tmp17053


}

ifres17047 = ifres17051


}

ifres17044 = ifres17047


} else {
tmp17060 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17044 = tmp17060


}

let__16638 := ifres17044
_ = let__16638

tmp17063 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16638)


if True == tmp17063 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16638
}


panic("unreachable")
})

tmp17064 := Call2(__e, ns2_1set, symshen_4_5non_1terminal_1name_6, tmp17043)


_ = tmp17064

tmp17065 := MakeNative1(func(__e *ControlFlow, V239 Obj) Obj {
tmp17066 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

return GEq(__e, V239, tmp17066)


panic("unreachable")
})

tmp17067 := Call2(__e, ns2_1set, symshen_4semicolon_2, tmp17065)


_ = tmp17067

tmp17068 := MakeNative1(func(__e *ControlFlow, V240 Obj) Obj {
tmp17077 := GConsP(__e, V240)

var ifres17069 Obj

if True == tmp17077 {
tmp17070 := Call1(__e, SymFn(symhead), V240)


let__16645 := tmp17070
_ = let__16645

tmp17071 := Call1(__e, SymFn(symtail), V240)


let__16646 := tmp17071
_ = let__16646

tmp17075 := Call1(__e, SymFn(symshen_4colon_1equal_2), let__16645)


var ifres17072 Obj

if True == tmp17075 {
tmp17073 := Call2(__e, SymFn(symshen_4comb), let__16646, symshen_4skip)


ifres17072 = tmp17073


} else {
tmp17074 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17072 = tmp17074


}

ifres17069 = ifres17072


} else {
tmp17076 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17069 = tmp17076


}

let__16644 := ifres17069
_ = let__16644

tmp17079 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16644)


if True == tmp17079 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16644
}


panic("unreachable")
})

tmp17080 := Call2(__e, ns2_1set, symshen_4_5colon_1equal_6, tmp17068)


_ = tmp17080

tmp17081 := MakeNative1(func(__e *ControlFlow, V244 Obj) Obj {
tmp17082 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":="))

return GEq(__e, tmp17082, V244)


panic("unreachable")
})

tmp17083 := Call2(__e, ns2_1set, symshen_4colon_1equal_2, tmp17081)


_ = tmp17083

tmp17084 := MakeNative1(func(__e *ControlFlow, V245 Obj) Obj {
tmp17085 := Call1(__e, SymFn(symshen_4_5syntax_1item_6), V245)


let__16648 := tmp17085
_ = let__16648

tmp17098 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16648)


var ifres17086 Obj

if True == tmp17098 {
tmp17087 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17086 = tmp17087


} else {
tmp17088 := Call1(__e, SymFn(symshen_4_5_1out), let__16648)


let__16649 := tmp17088
_ = let__16649

tmp17089 := Call1(__e, SymFn(symshen_4in_1_6), let__16648)


let__16650 := tmp17089
_ = let__16650

tmp17090 := Call1(__e, SymFn(symshen_4_5syntax_6), let__16650)


let__16651 := tmp17090
_ = let__16651

tmp17097 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16651)


var ifres17091 Obj

if True == tmp17097 {
tmp17092 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17091 = tmp17092


} else {
tmp17093 := Call1(__e, SymFn(symshen_4_5_1out), let__16651)


let__16652 := tmp17093
_ = let__16652

tmp17094 := Call1(__e, SymFn(symshen_4in_1_6), let__16651)


let__16653 := tmp17094
_ = let__16653

tmp17095 := GCons(__e, let__16649, let__16652)

tmp17096 := Call2(__e, SymFn(symshen_4comb), let__16653, tmp17095)


ifres17091 = tmp17096


}

ifres17086 = ifres17091


}

let__16647 := ifres17086
_ = let__16647

tmp17110 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16647)


if True == tmp17110 {
tmp17099 := Call1(__e, SymFn(symshen_4_5syntax_1item_6), V245)


let__16655 := tmp17099
_ = let__16655

tmp17106 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16655)


var ifres17100 Obj

if True == tmp17106 {
tmp17101 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17100 = tmp17101


} else {
tmp17102 := Call1(__e, SymFn(symshen_4_5_1out), let__16655)


let__16656 := tmp17102
_ = let__16656

tmp17103 := Call1(__e, SymFn(symshen_4in_1_6), let__16655)


let__16657 := tmp17103
_ = let__16657

tmp17104 := GCons(__e, let__16656, Nil)

tmp17105 := Call2(__e, SymFn(symshen_4comb), let__16657, tmp17104)


ifres17100 = tmp17105


}

let__16654 := ifres17100
_ = let__16654

tmp17108 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16654)


if True == tmp17108 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16654
}


} else {
return let__16647
}


panic("unreachable")
})

tmp17111 := Call2(__e, ns2_1set, symshen_4_5syntax_6, tmp17084)


_ = tmp17111

tmp17112 := MakeNative1(func(__e *ControlFlow, V257 Obj) Obj {
tmp17121 := GConsP(__e, V257)

var ifres17113 Obj

if True == tmp17121 {
tmp17114 := Call1(__e, SymFn(symhead), V257)


let__16659 := tmp17114
_ = let__16659

tmp17115 := Call1(__e, SymFn(symtail), V257)


let__16660 := tmp17115
_ = let__16660

tmp17119 := Call1(__e, SymFn(symshen_4syntax_1item_2), let__16659)


var ifres17116 Obj

if True == tmp17119 {
tmp17117 := Call2(__e, SymFn(symshen_4comb), let__16660, let__16659)


ifres17116 = tmp17117


} else {
tmp17118 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17116 = tmp17118


}

ifres17113 = ifres17116


} else {
tmp17120 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17113 = tmp17120


}

let__16658 := ifres17113
_ = let__16658

tmp17123 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16658)


if True == tmp17123 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16658
}


panic("unreachable")
})

tmp17124 := Call2(__e, ns2_1set, symshen_4_5syntax_1item_6, tmp17112)


_ = tmp17124

tmp17125 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V263 := __self1
_ = V263
tmp17155 := Call1(__e, SymFn(symshen_4colon_1equal_2), V263)


if True == tmp17155 {
return False
} else {
tmp17153 := Call1(__e, SymFn(symshen_4semicolon_2), V263)


if True == tmp17153 {
return False
} else {
tmp17151 := Call1(__e, SymFn(symatom_2), V263)


if True == tmp17151 {
return True
} else {
tmp17149 := GConsP(__e, V263)

var ifres17134 Obj

if True == tmp17149 {
tmp17147 := GHd(__e, V263)

tmp17148 := GEq(__e, symcons, tmp17147)

var ifres17135 Obj

if True == tmp17148 {
tmp17145 := GTl(__e, V263)

tmp17146 := GConsP(__e, tmp17145)

var ifres17136 Obj

if True == tmp17146 {
tmp17142 := GTl(__e, V263)

tmp17143 := GTl(__e, tmp17142)

tmp17144 := GConsP(__e, tmp17143)

var ifres17137 Obj

if True == tmp17144 {
tmp17138 := GTl(__e, V263)

tmp17139 := GTl(__e, tmp17138)

tmp17140 := GTl(__e, tmp17139)

tmp17141 := GEq(__e, Nil, tmp17140)

ifres17137 = tmp17141


} else {
ifres17137 = False


}

ifres17136 = ifres17137


} else {
ifres17136 = False


}

ifres17135 = ifres17136


} else {
ifres17135 = False


}

ifres17134 = ifres17135


} else {
ifres17134 = False


}

if True == ifres17134 {
tmp17130 := GTl(__e, V263)

tmp17131 := GHd(__e, tmp17130)

tmp17132 := Call1(__e, SymFn(symshen_4syntax_1item_2), tmp17131)


if True == tmp17132 {
tmp17126 := GTl(__e, V263)

tmp17127 := GTl(__e, tmp17126)

tmp17128 := GHd(__e, tmp17127)

if SymFn(symshen_4syntax_1item_2) == __self {
__self1 = tmp17128
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4syntax_1item_2), tmp17128)


} else {
return False
}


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

tmp17156 := Call2(__e, ns2_1set, symshen_4syntax_1item_2, tmp17125)


_ = tmp17156

tmp17157 := MakeNative1(func(__e *ControlFlow, V264 Obj) Obj {
tmp17158 := Call1(__e, SymFn(symshen_4_5colon_1equal_6), V264)


let__16662 := tmp17158
_ = let__16662

tmp17184 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16662)


var ifres17159 Obj

if True == tmp17184 {
tmp17160 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17159 = tmp17160


} else {
tmp17161 := Call1(__e, SymFn(symshen_4in_1_6), let__16662)


let__16663 := tmp17161
_ = let__16663

tmp17183 := GConsP(__e, let__16663)

var ifres17162 Obj

if True == tmp17183 {
tmp17163 := Call1(__e, SymFn(symhead), let__16663)


let__16664 := tmp17163
_ = let__16664

tmp17164 := Call1(__e, SymFn(symtail), let__16663)


let__16665 := tmp17164
_ = let__16665

tmp17181 := Call2(__e, SymFn(symshen_4hds_a_2), let__16665, symwhere)


var ifres17165 Obj

if True == tmp17181 {
tmp17166 := Call1(__e, SymFn(symtail), let__16665)


let__16666 := tmp17166
_ = let__16666

tmp17179 := GConsP(__e, let__16666)

var ifres17167 Obj

if True == tmp17179 {
tmp17168 := Call1(__e, SymFn(symhead), let__16666)


let__16667 := tmp17168
_ = let__16667

tmp17169 := Call1(__e, SymFn(symtail), let__16666)


let__16668 := tmp17169
_ = let__16668

tmp17176 := Call1(__e, SymFn(symshen_4semicolon_2), let__16664)


tmp17177 := GNot(__e, tmp17176)

var ifres17170 Obj

if True == tmp17177 {
tmp17171 := GCons(__e, let__16664, Nil)

tmp17172 := GCons(__e, let__16667, tmp17171)

tmp17173 := GCons(__e, symwhere, tmp17172)

tmp17174 := Call2(__e, SymFn(symshen_4comb), let__16668, tmp17173)


ifres17170 = tmp17174


} else {
tmp17175 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17170 = tmp17175


}

ifres17167 = ifres17170


} else {
tmp17178 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17167 = tmp17178


}

ifres17165 = ifres17167


} else {
tmp17180 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17165 = tmp17180


}

ifres17162 = ifres17165


} else {
tmp17182 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17162 = tmp17182


}

ifres17159 = ifres17162


}

let__16661 := ifres17159
_ = let__16661

tmp17203 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16661)


if True == tmp17203 {
tmp17185 := Call1(__e, SymFn(symshen_4_5colon_1equal_6), V264)


let__16670 := tmp17185
_ = let__16670

tmp17199 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16670)


var ifres17186 Obj

if True == tmp17199 {
tmp17187 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17186 = tmp17187


} else {
tmp17188 := Call1(__e, SymFn(symshen_4in_1_6), let__16670)


let__16671 := tmp17188
_ = let__16671

tmp17198 := GConsP(__e, let__16671)

var ifres17189 Obj

if True == tmp17198 {
tmp17190 := Call1(__e, SymFn(symhead), let__16671)


let__16672 := tmp17190
_ = let__16672

tmp17191 := Call1(__e, SymFn(symtail), let__16671)


let__16673 := tmp17191
_ = let__16673

tmp17195 := Call1(__e, SymFn(symshen_4semicolon_2), let__16672)


tmp17196 := GNot(__e, tmp17195)

var ifres17192 Obj

if True == tmp17196 {
tmp17193 := Call2(__e, SymFn(symshen_4comb), let__16673, let__16672)


ifres17192 = tmp17193


} else {
tmp17194 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17192 = tmp17194


}

ifres17189 = ifres17192


} else {
tmp17197 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres17189 = tmp17197


}

ifres17186 = ifres17189


}

let__16669 := ifres17186
_ = let__16669

tmp17201 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__16669)


if True == tmp17201 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__16669
}


} else {
return let__16661
}


panic("unreachable")
})

tmp17204 := Call2(__e, ns2_1set, symshen_4_5semantics_6, tmp17157)


_ = tmp17204

tmp17205 := MakeNative3(func(__e *ControlFlow, V286, V287, V288 Obj) Obj {
tmp17213 := GEq(__e, Nil, V288)

if True == tmp17213 {
return GCons(__e, symshen_4parse_1failure, Nil)
} else {
tmp17211 := GConsP(__e, V288)

if True == tmp17211 {
tmp17206 := GHd(__e, V288)

tmp17207 := Call3(__e, SymFn(symshen_4c_1rule_1_6shen), V286, tmp17206, V287)


tmp17208 := GTl(__e, V288)

tmp17209 := Call3(__e, SymFn(symshen_4c_1rules_1_6shen), V286, V287, tmp17208)


return TailCall2(__e, SymFn(symshen_4combine_1c_1code), tmp17207, tmp17209)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.c-rules->shen\n"))
}


}


panic("unreachable")
})

tmp17214 := Call2(__e, ns2_1set, symshen_4c_1rules_1_6shen, tmp17205)


_ = tmp17214

tmp17215 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall0(__e, SymFn(symfail))
panic("unreachable")
})

tmp17216 := Call2(__e, ns2_1set, symshen_4parse_1failure, tmp17215)


_ = tmp17216

tmp17217 := MakeNative2(func(__e *ControlFlow, V289, V290 Obj) Obj {
tmp17218 := GCons(__e, symResult, Nil)

tmp17219 := GCons(__e, symshen_4parse_1failure_2, tmp17218)

tmp17220 := GCons(__e, symResult, Nil)

tmp17221 := GCons(__e, V290, tmp17220)

tmp17222 := GCons(__e, tmp17219, tmp17221)

tmp17223 := GCons(__e, symif, tmp17222)

tmp17224 := GCons(__e, tmp17223, Nil)

tmp17225 := GCons(__e, V289, tmp17224)

tmp17226 := GCons(__e, symResult, tmp17225)

return GCons(__e, symlet, tmp17226)


panic("unreachable")
})

tmp17227 := Call2(__e, ns2_1set, symshen_4combine_1c_1code, tmp17217)


_ = tmp17227

tmp17228 := MakeNative3(func(__e *ControlFlow, V297, V298, V299 Obj) Obj {
tmp17240 := GConsP(__e, V298)

var ifres17233 Obj

if True == tmp17240 {
tmp17238 := GTl(__e, V298)

tmp17239 := GConsP(__e, tmp17238)

var ifres17234 Obj

if True == tmp17239 {
tmp17235 := GTl(__e, V298)

tmp17236 := GTl(__e, tmp17235)

tmp17237 := GEq(__e, Nil, tmp17236)

ifres17234 = tmp17237


} else {
ifres17234 = False


}

ifres17233 = ifres17234


} else {
ifres17233 = False


}

if True == ifres17233 {
tmp17229 := GHd(__e, V298)

tmp17230 := GTl(__e, V298)

tmp17231 := GHd(__e, tmp17230)

return TailCall4(__e, SymFn(symshen_4yacc_1syntax), V297, V299, tmp17229, tmp17231)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.c-rule->shen\n"))
}


panic("unreachable")
})

tmp17241 := Call2(__e, ns2_1set, symshen_4c_1rule_1_6shen, tmp17228)


_ = tmp17241

tmp17242 := MakeNative4(func(__e *ControlFlow, V308, V309, V310, V311 Obj) Obj {
tmp17301 := GEq(__e, Nil, V310)

var ifres17284 Obj

if True == tmp17301 {
tmp17300 := GConsP(__e, V311)

var ifres17285 Obj

if True == tmp17300 {
tmp17298 := GHd(__e, V311)

tmp17299 := GEq(__e, symwhere, tmp17298)

var ifres17286 Obj

if True == tmp17299 {
tmp17296 := GTl(__e, V311)

tmp17297 := GConsP(__e, tmp17296)

var ifres17287 Obj

if True == tmp17297 {
tmp17293 := GTl(__e, V311)

tmp17294 := GTl(__e, tmp17293)

tmp17295 := GConsP(__e, tmp17294)

var ifres17288 Obj

if True == tmp17295 {
tmp17289 := GTl(__e, V311)

tmp17290 := GTl(__e, tmp17289)

tmp17291 := GTl(__e, tmp17290)

tmp17292 := GEq(__e, Nil, tmp17291)

ifres17288 = tmp17292


} else {
ifres17288 = False


}

ifres17287 = ifres17288


} else {
ifres17287 = False


}

ifres17286 = ifres17287


} else {
ifres17286 = False


}

ifres17285 = ifres17286


} else {
ifres17285 = False


}

ifres17284 = ifres17285


} else {
ifres17284 = False


}

if True == ifres17284 {
tmp17243 := GTl(__e, V311)

tmp17244 := GHd(__e, tmp17243)

tmp17245 := Call1(__e, SymFn(symshen_4process_1yacc_1semantics), tmp17244)


tmp17246 := GTl(__e, V311)

tmp17247 := GTl(__e, tmp17246)

tmp17248 := GHd(__e, tmp17247)

tmp17249 := Call4(__e, SymFn(symshen_4yacc_1syntax), V308, V309, Nil, tmp17248)


tmp17250 := GCons(__e, symshen_4parse_1failure, Nil)

tmp17251 := GCons(__e, tmp17250, Nil)

tmp17252 := GCons(__e, tmp17249, tmp17251)

tmp17253 := GCons(__e, tmp17245, tmp17252)

return GCons(__e, symif, tmp17253)


} else {
tmp17282 := GEq(__e, Nil, V310)

if True == tmp17282 {
return TailCall3(__e, SymFn(symshen_4yacc_1semantics), V308, V309, V311)
} else {
tmp17280 := GConsP(__e, V310)

if True == tmp17280 {
tmp17277 := GHd(__e, V310)

tmp17278 := Call1(__e, SymFn(symshen_4non_1terminal_2), tmp17277)


if True == tmp17278 {
tmp17254 := GHd(__e, V310)

tmp17255 := GTl(__e, V310)

return TailCall5(__e, SymFn(symshen_4non_1terminalcode), V308, V309, tmp17254, tmp17255, V311)


} else {
tmp17274 := GHd(__e, V310)

tmp17275 := PrimGuard1(__e, symvariable_2, PrimIsVariable, tmp17274)

if True == tmp17275 {
tmp17256 := GHd(__e, V310)

tmp17257 := GTl(__e, V310)

return TailCall5(__e, SymFn(symshen_4variablecode), V308, V309, tmp17256, tmp17257, V311)


} else {
tmp17271 := GHd(__e, V310)

tmp17272 := GEq(__e, sym__, tmp17271)

if True == tmp17272 {
tmp17258 := GHd(__e, V310)

tmp17259 := GTl(__e, V310)

return TailCall5(__e, SymFn(symshen_4wildcardcode), V308, V309, tmp17258, tmp17259, V311)


} else {
tmp17268 := GHd(__e, V310)

tmp17269 := Call1(__e, SymFn(symatom_2), tmp17268)


if True == tmp17269 {
tmp17260 := GHd(__e, V310)

tmp17261 := GTl(__e, V310)

return TailCall5(__e, SymFn(symshen_4terminalcode), V308, V309, tmp17260, tmp17261, V311)


} else {
tmp17265 := GHd(__e, V310)

tmp17266 := GConsP(__e, tmp17265)

if True == tmp17266 {
tmp17262 := GHd(__e, V310)

tmp17263 := GTl(__e, V310)

return TailCall5(__e, SymFn(symshen_4conscode), V308, V309, tmp17262, tmp17263, V311)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.yacc-syntax\n"))
}


}


}


}


}


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.yacc-syntax\n"))
}


}


}


panic("unreachable")
})

tmp17302 := Call2(__e, ns2_1set, symshen_4yacc_1syntax, tmp17242)


_ = tmp17302

tmp17303 := MakeNative5(func(__e *ControlFlow, V312, V313, V314, V315, V316 Obj) Obj {
tmp17304 := Call2(__e, SymFn(symconcat), symParse, V314)


let__16674 := tmp17304
_ = let__16674

tmp17305 := Call2(__e, SymFn(symconcat), symAction, V314)


let__16675 := tmp17305
_ = let__16675

tmp17306 := Call2(__e, SymFn(symconcat), symRemainder, V314)


let__16676 := tmp17306
_ = let__16676

tmp17307 := GCons(__e, V313, Nil)

tmp17308 := GCons(__e, V314, tmp17307)

tmp17309 := GCons(__e, let__16674, Nil)

tmp17310 := GCons(__e, symshen_4parse_1failure_2, tmp17309)

tmp17311 := GCons(__e, symshen_4parse_1failure, Nil)

tmp17312 := GCons(__e, let__16674, Nil)

tmp17313 := GCons(__e, symshen_4in_1_6, tmp17312)

tmp17314 := Call4(__e, SymFn(symshen_4yacc_1syntax), V312, let__16676, V315, V316)


tmp17315 := GCons(__e, tmp17314, Nil)

tmp17316 := GCons(__e, tmp17313, tmp17315)

tmp17317 := GCons(__e, let__16676, tmp17316)

tmp17318 := GCons(__e, symlet, tmp17317)

let__16677 := tmp17318
_ = let__16677

tmp17328 := Call2(__e, SymFn(symshen_4occurs_1check_2), V314, V316)


var ifres17326 Obj

if True == tmp17328 {
ifres17326 = True


} else {
tmp17327 := Call2(__e, SymFn(symshen_4occurs_1check_2), let__16675, V316)


ifres17326 = tmp17327


}

var ifres17319 Obj

if True == ifres17326 {
tmp17320 := GCons(__e, let__16674, Nil)

tmp17321 := GCons(__e, symshen_4_5_1out, tmp17320)

tmp17322 := GCons(__e, let__16677, Nil)

tmp17323 := GCons(__e, tmp17321, tmp17322)

tmp17324 := GCons(__e, let__16675, tmp17323)

tmp17325 := GCons(__e, symlet, tmp17324)

ifres17319 = tmp17325


} else {
ifres17319 = let__16677


}

tmp17329 := GCons(__e, ifres17319, Nil)

tmp17330 := GCons(__e, tmp17311, tmp17329)

tmp17331 := GCons(__e, tmp17310, tmp17330)

tmp17332 := GCons(__e, symif, tmp17331)

tmp17333 := GCons(__e, tmp17332, Nil)

tmp17334 := GCons(__e, tmp17308, tmp17333)

tmp17335 := GCons(__e, let__16674, tmp17334)

return GCons(__e, symlet, tmp17335)


panic("unreachable")
})

tmp17336 := Call2(__e, ns2_1set, symshen_4non_1terminalcode, tmp17303)


_ = tmp17336

tmp17337 := MakeNative5(func(__e *ControlFlow, V321, V322, V323, V324, V325 Obj) Obj {
tmp17338 := Call1(__e, SymFn(symgensym), symRemainder)


let__16678 := tmp17338
_ = let__16678

tmp17339 := GCons(__e, V322, Nil)

tmp17340 := GCons(__e, symcons_2, tmp17339)

tmp17341 := GCons(__e, V322, Nil)

tmp17342 := GCons(__e, symtail, tmp17341)

tmp17343 := Call4(__e, SymFn(symshen_4yacc_1syntax), V321, let__16678, V324, V325)


tmp17344 := GCons(__e, tmp17343, Nil)

tmp17345 := GCons(__e, tmp17342, tmp17344)

tmp17346 := GCons(__e, let__16678, tmp17345)

tmp17347 := GCons(__e, symlet, tmp17346)

let__16679 := tmp17347
_ = let__16679

tmp17355 := Call2(__e, SymFn(symshen_4occurs_1check_2), V323, V325)


var ifres17348 Obj

if True == tmp17355 {
tmp17349 := GCons(__e, V322, Nil)

tmp17350 := GCons(__e, symhead, tmp17349)

tmp17351 := GCons(__e, let__16679, Nil)

tmp17352 := GCons(__e, tmp17350, tmp17351)

tmp17353 := GCons(__e, V323, tmp17352)

tmp17354 := GCons(__e, symlet, tmp17353)

ifres17348 = tmp17354


} else {
ifres17348 = let__16679


}

tmp17356 := GCons(__e, symshen_4parse_1failure, Nil)

tmp17357 := GCons(__e, tmp17356, Nil)

tmp17358 := GCons(__e, ifres17348, tmp17357)

tmp17359 := GCons(__e, tmp17340, tmp17358)

return GCons(__e, symif, tmp17359)


panic("unreachable")
})

tmp17360 := Call2(__e, ns2_1set, symshen_4variablecode, tmp17337)


_ = tmp17360

tmp17361 := MakeNative5(func(__e *ControlFlow, V328, V329, V330, V331, V332 Obj) Obj {
tmp17362 := Call1(__e, SymFn(symgensym), symRemainder)


let__16680 := tmp17362
_ = let__16680

tmp17363 := GCons(__e, V329, Nil)

tmp17364 := GCons(__e, symcons_2, tmp17363)

tmp17365 := GCons(__e, V329, Nil)

tmp17366 := GCons(__e, symtail, tmp17365)

tmp17367 := Call4(__e, SymFn(symshen_4yacc_1syntax), V328, let__16680, V331, V332)


tmp17368 := GCons(__e, tmp17367, Nil)

tmp17369 := GCons(__e, tmp17366, tmp17368)

tmp17370 := GCons(__e, let__16680, tmp17369)

tmp17371 := GCons(__e, symlet, tmp17370)

tmp17372 := GCons(__e, symshen_4parse_1failure, Nil)

tmp17373 := GCons(__e, tmp17372, Nil)

tmp17374 := GCons(__e, tmp17371, tmp17373)

tmp17375 := GCons(__e, tmp17364, tmp17374)

return GCons(__e, symif, tmp17375)


panic("unreachable")
})

tmp17376 := Call2(__e, ns2_1set, symshen_4wildcardcode, tmp17361)


_ = tmp17376

tmp17377 := MakeNative5(func(__e *ControlFlow, V334, V335, V336, V337, V338 Obj) Obj {
tmp17378 := Call1(__e, SymFn(symgensym), symRemainder)


let__16681 := tmp17378
_ = let__16681

tmp17379 := GCons(__e, V336, Nil)

tmp17380 := GCons(__e, V335, tmp17379)

tmp17381 := GCons(__e, symshen_4hds_a_2, tmp17380)

tmp17382 := GCons(__e, V335, Nil)

tmp17383 := GCons(__e, symtail, tmp17382)

tmp17384 := Call4(__e, SymFn(symshen_4yacc_1syntax), V334, let__16681, V337, V338)


tmp17385 := GCons(__e, tmp17384, Nil)

tmp17386 := GCons(__e, tmp17383, tmp17385)

tmp17387 := GCons(__e, let__16681, tmp17386)

tmp17388 := GCons(__e, symlet, tmp17387)

tmp17389 := GCons(__e, symshen_4parse_1failure, Nil)

tmp17390 := GCons(__e, tmp17389, Nil)

tmp17391 := GCons(__e, tmp17388, tmp17390)

tmp17392 := GCons(__e, tmp17381, tmp17391)

return GCons(__e, symif, tmp17392)


panic("unreachable")
})

tmp17393 := Call2(__e, ns2_1set, symshen_4terminalcode, tmp17377)


_ = tmp17393

tmp17394 := MakeNative2(func(__e *ControlFlow, V347, V348 Obj) Obj {
tmp17399 := GConsP(__e, V347)

var ifres17396 Obj

if True == tmp17399 {
tmp17397 := GHd(__e, V347)

tmp17398 := GEq(__e, tmp17397, V348)

ifres17396 = tmp17398


} else {
ifres17396 = False


}

if True == ifres17396 {
return True
} else {
return False
}


panic("unreachable")
})

tmp17400 := Call2(__e, ns2_1set, symshen_4hds_a_2, tmp17394)


_ = tmp17400

tmp17401 := MakeNative5(func(__e *ControlFlow, V349, V350, V351, V352, V353 Obj) Obj {
tmp17402 := Call1(__e, SymFn(symgensym), symRemainder)


let__16682 := tmp17402
_ = let__16682

tmp17403 := Call1(__e, SymFn(symgensym), symHd)


let__16683 := tmp17403
_ = let__16683

tmp17404 := Call1(__e, SymFn(symgensym), symTl)


let__16684 := tmp17404
_ = let__16684

tmp17405 := GCons(__e, V350, Nil)

tmp17406 := GCons(__e, symshen_4ccons_2, tmp17405)

tmp17407 := GCons(__e, V350, Nil)

tmp17408 := GCons(__e, symhead, tmp17407)

tmp17409 := GCons(__e, V350, Nil)

tmp17410 := GCons(__e, symtail, tmp17409)

tmp17411 := Call1(__e, SymFn(symshen_4decons), V351)


tmp17412 := GCons(__e, sym_5end_6, Nil)

tmp17413 := Call2(__e, SymFn(symappend), tmp17411, tmp17412)


tmp17414 := Call4(__e, SymFn(symshen_4yacc_1syntax), V349, let__16684, V352, V353)


tmp17415 := GCons(__e, tmp17414, Nil)

tmp17416 := GCons(__e, symshen_4processed, tmp17415)

tmp17417 := Call4(__e, SymFn(symshen_4yacc_1syntax), V349, let__16683, tmp17413, tmp17416)


tmp17418 := GCons(__e, tmp17417, Nil)

tmp17419 := GCons(__e, tmp17410, tmp17418)

tmp17420 := GCons(__e, let__16684, tmp17419)

tmp17421 := GCons(__e, tmp17408, tmp17420)

tmp17422 := GCons(__e, let__16683, tmp17421)

tmp17423 := GCons(__e, symlet, tmp17422)

tmp17424 := GCons(__e, symshen_4parse_1failure, Nil)

tmp17425 := GCons(__e, tmp17424, Nil)

tmp17426 := GCons(__e, tmp17423, tmp17425)

tmp17427 := GCons(__e, tmp17406, tmp17426)

return GCons(__e, symif, tmp17427)


panic("unreachable")
})

tmp17428 := Call2(__e, ns2_1set, symshen_4conscode, tmp17401)


_ = tmp17428

tmp17429 := MakeNative1(func(__e *ControlFlow, V367 Obj) Obj {
tmp17439 := GConsP(__e, V367)

var ifres17436 Obj

if True == tmp17439 {
tmp17437 := GHd(__e, V367)

tmp17438 := GConsP(__e, tmp17437)

ifres17436 = tmp17438


} else {
ifres17436 = False


}

if True == ifres17436 {
return True
} else {
tmp17434 := GConsP(__e, V367)

var ifres17431 Obj

if True == tmp17434 {
tmp17432 := GHd(__e, V367)

tmp17433 := GEq(__e, Nil, tmp17432)

ifres17431 = tmp17433


} else {
ifres17431 = False


}

if True == ifres17431 {
return True
} else {
return False
}


}


panic("unreachable")
})

tmp17440 := Call2(__e, ns2_1set, symshen_4ccons_2, tmp17429)


_ = tmp17440

tmp17441 := MakeNative1(func(__e *ControlFlow, V368 Obj) Obj {
tmp17464 := GConsP(__e, V368)

var ifres17449 Obj

if True == tmp17464 {
tmp17462 := GHd(__e, V368)

tmp17463 := GEq(__e, symcons, tmp17462)

var ifres17450 Obj

if True == tmp17463 {
tmp17460 := GTl(__e, V368)

tmp17461 := GConsP(__e, tmp17460)

var ifres17451 Obj

if True == tmp17461 {
tmp17457 := GTl(__e, V368)

tmp17458 := GTl(__e, tmp17457)

tmp17459 := GConsP(__e, tmp17458)

var ifres17452 Obj

if True == tmp17459 {
tmp17453 := GTl(__e, V368)

tmp17454 := GTl(__e, tmp17453)

tmp17455 := GTl(__e, tmp17454)

tmp17456 := GEq(__e, Nil, tmp17455)

ifres17452 = tmp17456


} else {
ifres17452 = False


}

ifres17451 = ifres17452


} else {
ifres17451 = False


}

ifres17450 = ifres17451


} else {
ifres17450 = False


}

ifres17449 = ifres17450


} else {
ifres17449 = False


}

if True == ifres17449 {
tmp17442 := GTl(__e, V368)

tmp17443 := GHd(__e, tmp17442)

tmp17444 := GTl(__e, V368)

tmp17445 := GTl(__e, tmp17444)

tmp17446 := GHd(__e, tmp17445)

tmp17447 := Call1(__e, SymFn(symshen_4decons), tmp17446)


return GCons(__e, tmp17443, tmp17447)


} else {
return V368
}


panic("unreachable")
})

tmp17465 := Call2(__e, ns2_1set, symshen_4decons, tmp17441)


_ = tmp17465

tmp17466 := MakeNative2(func(__e *ControlFlow, V369, V370 Obj) Obj {
tmp17467 := GCons(__e, V370, Nil)

return GCons(__e, V369, tmp17467)


panic("unreachable")
})

tmp17468 := Call2(__e, ns2_1set, symshen_4comb, tmp17466)


_ = tmp17468

tmp17469 := MakeNative3(func(__e *ControlFlow, V375, V376, V377 Obj) Obj {
tmp17486 := GConsP(__e, V377)

var ifres17476 Obj

if True == tmp17486 {
tmp17484 := GHd(__e, V377)

tmp17485 := GEq(__e, symshen_4processed, tmp17484)

var ifres17477 Obj

if True == tmp17485 {
tmp17482 := GTl(__e, V377)

tmp17483 := GConsP(__e, tmp17482)

var ifres17478 Obj

if True == tmp17483 {
tmp17479 := GTl(__e, V377)

tmp17480 := GTl(__e, tmp17479)

tmp17481 := GEq(__e, Nil, tmp17480)

ifres17478 = tmp17481


} else {
ifres17478 = False


}

ifres17477 = ifres17478


} else {
ifres17477 = False


}

ifres17476 = ifres17477


} else {
ifres17476 = False


}

if True == ifres17476 {
tmp17470 := GTl(__e, V377)

return GHd(__e, tmp17470)


} else {
tmp17471 := Call1(__e, SymFn(symshen_4process_1yacc_1semantics), V377)


let__16685 := tmp17471
_ = let__16685

tmp17472 := Call2(__e, SymFn(symshen_4use_1type_1info), V375, let__16685)


let__16686 := tmp17472
_ = let__16686

tmp17473 := GCons(__e, let__16686, Nil)

tmp17474 := GCons(__e, V376, tmp17473)

return GCons(__e, symshen_4comb, tmp17474)


}


panic("unreachable")
})

tmp17487 := Call2(__e, ns2_1set, symshen_4yacc_1semantics, tmp17469)


_ = tmp17487

tmp17488 := MakeNative2(func(__e *ControlFlow, V383, V384 Obj) Obj {
tmp17653 := GConsP(__e, V383)

var ifres17497 Obj

if True == tmp17653 {
tmp17651 := GHd(__e, V383)

tmp17652 := GEq(__e, sym_i, tmp17651)

var ifres17498 Obj

if True == tmp17652 {
tmp17649 := GTl(__e, V383)

tmp17650 := GConsP(__e, tmp17649)

var ifres17499 Obj

if True == tmp17650 {
tmp17646 := GTl(__e, V383)

tmp17647 := GHd(__e, tmp17646)

tmp17648 := GConsP(__e, tmp17647)

var ifres17500 Obj

if True == tmp17648 {
tmp17642 := GTl(__e, V383)

tmp17643 := GHd(__e, tmp17642)

tmp17644 := GHd(__e, tmp17643)

tmp17645 := GEq(__e, symlist, tmp17644)

var ifres17501 Obj

if True == tmp17645 {
tmp17638 := GTl(__e, V383)

tmp17639 := GHd(__e, tmp17638)

tmp17640 := GTl(__e, tmp17639)

tmp17641 := GConsP(__e, tmp17640)

var ifres17502 Obj

if True == tmp17641 {
tmp17633 := GTl(__e, V383)

tmp17634 := GHd(__e, tmp17633)

tmp17635 := GTl(__e, tmp17634)

tmp17636 := GTl(__e, tmp17635)

tmp17637 := GEq(__e, Nil, tmp17636)

var ifres17503 Obj

if True == tmp17637 {
tmp17630 := GTl(__e, V383)

tmp17631 := GTl(__e, tmp17630)

tmp17632 := GConsP(__e, tmp17631)

var ifres17504 Obj

if True == tmp17632 {
tmp17626 := GTl(__e, V383)

tmp17627 := GTl(__e, tmp17626)

tmp17628 := GHd(__e, tmp17627)

tmp17629 := GEq(__e, sym_1_1_6, tmp17628)

var ifres17505 Obj

if True == tmp17629 {
tmp17622 := GTl(__e, V383)

tmp17623 := GTl(__e, tmp17622)

tmp17624 := GTl(__e, tmp17623)

tmp17625 := GConsP(__e, tmp17624)

var ifres17506 Obj

if True == tmp17625 {
tmp17617 := GTl(__e, V383)

tmp17618 := GTl(__e, tmp17617)

tmp17619 := GTl(__e, tmp17618)

tmp17620 := GHd(__e, tmp17619)

tmp17621 := GConsP(__e, tmp17620)

var ifres17507 Obj

if True == tmp17621 {
tmp17611 := GTl(__e, V383)

tmp17612 := GTl(__e, tmp17611)

tmp17613 := GTl(__e, tmp17612)

tmp17614 := GHd(__e, tmp17613)

tmp17615 := GHd(__e, tmp17614)

tmp17616 := GEq(__e, symstr, tmp17615)

var ifres17508 Obj

if True == tmp17616 {
tmp17605 := GTl(__e, V383)

tmp17606 := GTl(__e, tmp17605)

tmp17607 := GTl(__e, tmp17606)

tmp17608 := GHd(__e, tmp17607)

tmp17609 := GTl(__e, tmp17608)

tmp17610 := GConsP(__e, tmp17609)

var ifres17509 Obj

if True == tmp17610 {
tmp17598 := GTl(__e, V383)

tmp17599 := GTl(__e, tmp17598)

tmp17600 := GTl(__e, tmp17599)

tmp17601 := GHd(__e, tmp17600)

tmp17602 := GTl(__e, tmp17601)

tmp17603 := GHd(__e, tmp17602)

tmp17604 := GConsP(__e, tmp17603)

var ifres17510 Obj

if True == tmp17604 {
tmp17590 := GTl(__e, V383)

tmp17591 := GTl(__e, tmp17590)

tmp17592 := GTl(__e, tmp17591)

tmp17593 := GHd(__e, tmp17592)

tmp17594 := GTl(__e, tmp17593)

tmp17595 := GHd(__e, tmp17594)

tmp17596 := GHd(__e, tmp17595)

tmp17597 := GEq(__e, symlist, tmp17596)

var ifres17511 Obj

if True == tmp17597 {
tmp17582 := GTl(__e, V383)

tmp17583 := GTl(__e, tmp17582)

tmp17584 := GTl(__e, tmp17583)

tmp17585 := GHd(__e, tmp17584)

tmp17586 := GTl(__e, tmp17585)

tmp17587 := GHd(__e, tmp17586)

tmp17588 := GTl(__e, tmp17587)

tmp17589 := GConsP(__e, tmp17588)

var ifres17512 Obj

if True == tmp17589 {
tmp17573 := GTl(__e, V383)

tmp17574 := GTl(__e, tmp17573)

tmp17575 := GTl(__e, tmp17574)

tmp17576 := GHd(__e, tmp17575)

tmp17577 := GTl(__e, tmp17576)

tmp17578 := GHd(__e, tmp17577)

tmp17579 := GTl(__e, tmp17578)

tmp17580 := GTl(__e, tmp17579)

tmp17581 := GEq(__e, Nil, tmp17580)

var ifres17513 Obj

if True == tmp17581 {
tmp17566 := GTl(__e, V383)

tmp17567 := GTl(__e, tmp17566)

tmp17568 := GTl(__e, tmp17567)

tmp17569 := GHd(__e, tmp17568)

tmp17570 := GTl(__e, tmp17569)

tmp17571 := GTl(__e, tmp17570)

tmp17572 := GConsP(__e, tmp17571)

var ifres17514 Obj

if True == tmp17572 {
tmp17558 := GTl(__e, V383)

tmp17559 := GTl(__e, tmp17558)

tmp17560 := GTl(__e, tmp17559)

tmp17561 := GHd(__e, tmp17560)

tmp17562 := GTl(__e, tmp17561)

tmp17563 := GTl(__e, tmp17562)

tmp17564 := GTl(__e, tmp17563)

tmp17565 := GEq(__e, Nil, tmp17564)

var ifres17515 Obj

if True == tmp17565 {
tmp17553 := GTl(__e, V383)

tmp17554 := GTl(__e, tmp17553)

tmp17555 := GTl(__e, tmp17554)

tmp17556 := GTl(__e, tmp17555)

tmp17557 := GConsP(__e, tmp17556)

var ifres17516 Obj

if True == tmp17557 {
tmp17547 := GTl(__e, V383)

tmp17548 := GTl(__e, tmp17547)

tmp17549 := GTl(__e, tmp17548)

tmp17550 := GTl(__e, tmp17549)

tmp17551 := GHd(__e, tmp17550)

tmp17552 := GEq(__e, sym_j, tmp17551)

var ifres17517 Obj

if True == tmp17552 {
tmp17541 := GTl(__e, V383)

tmp17542 := GTl(__e, tmp17541)

tmp17543 := GTl(__e, tmp17542)

tmp17544 := GTl(__e, tmp17543)

tmp17545 := GTl(__e, tmp17544)

tmp17546 := GEq(__e, Nil, tmp17545)

var ifres17518 Obj

if True == tmp17546 {
tmp17528 := GTl(__e, V383)

tmp17529 := GHd(__e, tmp17528)

tmp17530 := GTl(__e, tmp17529)

tmp17531 := GHd(__e, tmp17530)

tmp17532 := GTl(__e, V383)

tmp17533 := GTl(__e, tmp17532)

tmp17534 := GTl(__e, tmp17533)

tmp17535 := GHd(__e, tmp17534)

tmp17536 := GTl(__e, tmp17535)

tmp17537 := GHd(__e, tmp17536)

tmp17538 := GTl(__e, tmp17537)

tmp17539 := GHd(__e, tmp17538)

tmp17540 := GEq(__e, tmp17531, tmp17539)

var ifres17519 Obj

if True == tmp17540 {
tmp17520 := GTl(__e, V383)

tmp17521 := GTl(__e, tmp17520)

tmp17522 := GTl(__e, tmp17521)

tmp17523 := GHd(__e, tmp17522)

tmp17524 := GTl(__e, tmp17523)

tmp17525 := GTl(__e, tmp17524)

tmp17526 := GHd(__e, tmp17525)

tmp17527 := Call1(__e, SymFn(symshen_4monomorphic_2), tmp17526)


ifres17519 = tmp17527


} else {
ifres17519 = False


}

ifres17518 = ifres17519


} else {
ifres17518 = False


}

ifres17517 = ifres17518


} else {
ifres17517 = False


}

ifres17516 = ifres17517


} else {
ifres17516 = False


}

ifres17515 = ifres17516


} else {
ifres17515 = False


}

ifres17514 = ifres17515


} else {
ifres17514 = False


}

ifres17513 = ifres17514


} else {
ifres17513 = False


}

ifres17512 = ifres17513


} else {
ifres17512 = False


}

ifres17511 = ifres17512


} else {
ifres17511 = False


}

ifres17510 = ifres17511


} else {
ifres17510 = False


}

ifres17509 = ifres17510


} else {
ifres17509 = False


}

ifres17508 = ifres17509


} else {
ifres17508 = False


}

ifres17507 = ifres17508


} else {
ifres17507 = False


}

ifres17506 = ifres17507


} else {
ifres17506 = False


}

ifres17505 = ifres17506


} else {
ifres17505 = False


}

ifres17504 = ifres17505


} else {
ifres17504 = False


}

ifres17503 = ifres17504


} else {
ifres17503 = False


}

ifres17502 = ifres17503


} else {
ifres17502 = False


}

ifres17501 = ifres17502


} else {
ifres17501 = False


}

ifres17500 = ifres17501


} else {
ifres17500 = False


}

ifres17499 = ifres17500


} else {
ifres17499 = False


}

ifres17498 = ifres17499


} else {
ifres17498 = False


}

ifres17497 = ifres17498


} else {
ifres17497 = False


}

if True == ifres17497 {
tmp17489 := GTl(__e, V383)

tmp17490 := GTl(__e, tmp17489)

tmp17491 := GTl(__e, tmp17490)

tmp17492 := GHd(__e, tmp17491)

tmp17493 := GTl(__e, tmp17492)

tmp17494 := GTl(__e, tmp17493)

tmp17495 := GCons(__e, V384, tmp17494)

return GCons(__e, symtype, tmp17495)


} else {
return V384
}


panic("unreachable")
})

tmp17654 := Call2(__e, ns2_1set, symshen_4use_1type_1info, tmp17488)


_ = tmp17654

tmp17655 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V387 := __self1
_ = V387
tmp17663 := PrimGuard1(__e, symvariable_2, PrimIsVariable, V387)

if True == tmp17663 {
return False
} else {
tmp17661 := GConsP(__e, V387)

if True == tmp17661 {
tmp17658 := GHd(__e, V387)

tmp17659 := Call1(__e, SymFn(symshen_4monomorphic_2), tmp17658)


if True == tmp17659 {
tmp17656 := GTl(__e, V387)

if SymFn(symshen_4monomorphic_2) == __self {
__self1 = tmp17656
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4monomorphic_2), tmp17656)


} else {
return False
}


} else {
return True
}


}


panic("unreachable")
})
return __self
})()

tmp17664 := Call2(__e, ns2_1set, symshen_4monomorphic_2, tmp17655)


_ = tmp17664

tmp17665 := MakeNative1(func(__e *ControlFlow, V388 Obj) Obj {
tmp17687 := GConsP(__e, V388)

var ifres17673 Obj

if True == tmp17687 {
tmp17685 := GHd(__e, V388)

tmp17686 := GEq(__e, symprotect, tmp17685)

var ifres17674 Obj

if True == tmp17686 {
tmp17683 := GTl(__e, V388)

tmp17684 := GConsP(__e, tmp17683)

var ifres17675 Obj

if True == tmp17684 {
tmp17680 := GTl(__e, V388)

tmp17681 := GTl(__e, tmp17680)

tmp17682 := GEq(__e, Nil, tmp17681)

var ifres17676 Obj

if True == tmp17682 {
tmp17677 := GTl(__e, V388)

tmp17678 := GHd(__e, tmp17677)

tmp17679 := Call1(__e, SymFn(symshen_4non_1terminal_2), tmp17678)


ifres17676 = tmp17679


} else {
ifres17676 = False


}

ifres17675 = ifres17676


} else {
ifres17675 = False


}

ifres17674 = ifres17675


} else {
ifres17674 = False


}

ifres17673 = ifres17674


} else {
ifres17673 = False


}

if True == ifres17673 {
tmp17666 := GTl(__e, V388)

return GHd(__e, tmp17666)


} else {
tmp17671 := GConsP(__e, V388)

if True == tmp17671 {
tmp17667 := MakeNative1(func(__e *ControlFlow, Z389 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4process_1yacc_1semantics), Z389)
panic("unreachable")
})

return TailCall2(__e, SymFn(symmap), tmp17667, V388)


} else {
tmp17669 := Call1(__e, SymFn(symshen_4non_1terminal_2), V388)


if True == tmp17669 {
return TailCall2(__e, SymFn(symconcat), symAction, V388)
} else {
return V388
}


}


}


panic("unreachable")
})

tmp17688 := Call2(__e, ns2_1set, symshen_4process_1yacc_1semantics, tmp17665)


_ = tmp17688

tmp17689 := MakeNative1(func(__e *ControlFlow, V392 Obj) Obj {
tmp17700 := GConsP(__e, V392)

var ifres17693 Obj

if True == tmp17700 {
tmp17698 := GTl(__e, V392)

tmp17699 := GConsP(__e, tmp17698)

var ifres17694 Obj

if True == tmp17699 {
tmp17695 := GTl(__e, V392)

tmp17696 := GTl(__e, tmp17695)

tmp17697 := GEq(__e, Nil, tmp17696)

ifres17694 = tmp17697


} else {
ifres17694 = False


}

ifres17693 = ifres17694


} else {
ifres17693 = False


}

if True == ifres17693 {
tmp17690 := GTl(__e, V392)

return GHd(__e, tmp17690)


} else {
tmp17691 := GTl(__e, V392)

return GHd(__e, tmp17691)


}


panic("unreachable")
})

tmp17701 := Call2(__e, ns2_1set, symshen_4_5_1out, tmp17689)


_ = tmp17701

tmp17702 := MakeNative1(func(__e *ControlFlow, V393 Obj) Obj {
return GHd(__e, V393)
panic("unreachable")
})

tmp17703 := Call2(__e, ns2_1set, symshen_4in_1_6, tmp17702)


_ = tmp17703

tmp17704 := MakeNative1(func(__e *ControlFlow, V394 Obj) Obj {
tmp17705 := GCons(__e, V394, Nil)

return GCons(__e, Nil, tmp17705)


panic("unreachable")
})

tmp17706 := Call2(__e, ns2_1set, sym_5_b_6, tmp17704)


_ = tmp17706

tmp17707 := MakeNative1(func(__e *ControlFlow, V395 Obj) Obj {
tmp17708 := GCons(__e, Nil, Nil)

return GCons(__e, V395, tmp17708)


panic("unreachable")
})

tmp17709 := Call2(__e, ns2_1set, sym_5e_6, tmp17707)


_ = tmp17709

tmp17710 := MakeNative1(func(__e *ControlFlow, V398 Obj) Obj {
tmp17713 := GEq(__e, Nil, V398)

if True == tmp17713 {
tmp17711 := GCons(__e, Nil, Nil)

return GCons(__e, Nil, tmp17711)


} else {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
}


panic("unreachable")
})

return TailCall2(__e, ns2_1set, sym_5end_6, tmp17710)




panic("unreachable")
})

