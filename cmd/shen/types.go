//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var TypesMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp17743 := MakeNative2(func(__e *ControlFlow, V6034, V6035 Obj) Obj {
tmp17744 := MakeNative0(func(__e *ControlFlow) Obj {
tmp17745 := Call1(__e, SymFn(symshen_4prolog_1abstraction), V6035)


return TailCall1(__e, SymFn(symeval_1kl), tmp17745)


panic("unreachable")
})

return TailCall3(__e, SymFn(symshen_4declare_1with_1signature), V6034, V6035, tmp17744)


panic("unreachable")
})

tmp17746 := Call2(__e, ns2_1set, symdeclare, tmp17743)


_ = tmp17746

tmp17747 := MakeNative3(func(__e *ControlFlow, V6036, V6037, V6038 Obj) Obj {
tmp17748 := Call1(__e, SymFn(symshen_4rectify_1type), V6037)


let__17714 := tmp17748
_ = let__17714

tmp17749 := MakeNative1(func(__e *ControlFlow, Z6041 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z6042 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z6043 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z6044 Obj) Obj {
tmp17750 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp17750

tmp17751 := Call2(__e, SymFn(symshen_4deref), V6036, Z6041)


tmp17752 := Call1(__e, SymFn(symreceive), tmp17751)


tmp17753 := Call2(__e, SymFn(symshen_4deref), let__17714, Z6041)


tmp17754 := Call1(__e, SymFn(symreceive), tmp17753)


return TailCall6(__e, SymFn(symshen_4variancy), tmp17752, tmp17754, Z6041, Z6042, Z6043, Z6044)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp17755 := Call0(__e, SymFn(symshen_4prolog_1vector))


tmp17756 := Call1(__e, tmp17749, tmp17755)


tmp17757 := Call1(__e, SymFn(symvector), MakeInteger(0))


tmp17758 := Call2(__e, SymFn(sym_8v), MakeInteger(0), tmp17757)


tmp17759 := Call2(__e, SymFn(sym_8v), True, tmp17758)


tmp17760 := Call1(__e, tmp17756, tmp17759)


tmp17761 := Call1(__e, tmp17760, MakeInteger(0))


tmp17762 := MakeNative0(func(__e *ControlFlow) Obj {
return True
panic("unreachable")
})

tmp17763 := Call1(__e, tmp17761, tmp17762)


let__17715 := tmp17763
_ = let__17715

tmp17764 := Call1(__e, SymFn(symthaw), V6038)


let__17716 := tmp17764
_ = let__17716

tmp17765 := GValue(__e, symshen_4_dsigf_d)

tmp17766 := Call3(__e, SymFn(symshen_4assoc_1_6), V6036, let__17716, tmp17765)


tmp17767 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp17766)

let__17717 := tmp17767
_ = let__17717

return V6036


panic("unreachable")
})

tmp17768 := Call2(__e, ns2_1set, symshen_4declare_1with_1signature, tmp17747)


_ = tmp17768

tmp17769 := MakeNative6(func(__e *ControlFlow, V6047, V6048, V6049, V6050, V6051, V6052 Obj) Obj {
tmp17780 := Call1(__e, SymFn(symshen_4unlocked_2), V6050)


if True == tmp17780 {
tmp17770 := Call1(__e, SymFn(symshen_4newpv), V6049)


let__17718 := tmp17770
_ = let__17718

tmp17771 := Call1(__e, SymFn(symshen_4newpv), V6049)


let__17719 := tmp17771
_ = let__17719

tmp17772 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp17772

tmp17773 := GCons(__e, V6047, Nil)

tmp17774 := GCons(__e, symfn, tmp17773)

tmp17775 := MakeNative0(func(__e *ControlFlow) Obj {
tmp17776 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4variants_2), V6047, let__17719, V6048, V6049, V6050, V6051, V6052)
return nil
panic("unreachable")
})

__e.TailApply(SymFn(symshen_4variancy_1signature), V6047, let__17718, let__17719, V6049, V6050, V6051, tmp17776)
return nil


panic("unreachable")
})

tmp17777 := Call(__e, SymFn(symshen_4system_1S_1h), tmp17774, let__17718, Nil, V6049, V6050, V6051, tmp17775)


tmp17778 := Call2(__e, SymFn(symshen_4gc), V6049, tmp17777)


return TailCall2(__e, SymFn(symshen_4gc), V6049, tmp17778)


} else {
return False
}


panic("unreachable")
})

tmp17781 := Call2(__e, ns2_1set, symshen_4variancy, tmp17769)


_ = tmp17781

tmp17782 := MakeNative(func(__e *ControlFlow) {
V6055 := __e.Get(1)
V6056 := __e.Get(2)
V6057 := __e.Get(3)
V6058 := __e.Get(4)
V6059 := __e.Get(5)
V6060 := __e.Get(6)
V6061 := __e.Get(7)
__e.ReturnDirect(func() Obj {
let__17720 := GAdd(__e, V6060, MakeInteger(1))
_ = let__17720

tmp17831 := Call1(__e, SymFn(symshen_4unlocked_2), V6059)


var ifres17784 Obj

if True == tmp17831 {
tmp17785 := Call2(__e, SymFn(symshen_4lazyderef), V6057, V6058)


let__17722 := tmp17785
_ = let__17722

tmp17786 := MakeNative1(func(__e *ControlFlow, Z6066 Obj) Obj {
tmp17787 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp17787

tmp17788 := MakeNative0(func(__e *ControlFlow) Obj {
tmp17789 := Call2(__e, SymFn(symshen_4deref), V6055, V6058)


tmp17790 := Call1(__e, SymFn(symarity), tmp17789)


tmp17791 := GEq(__e, tmp17790, MakeInteger(0))

tmp17792 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall4(__e, SymFn(symshen_4cut), V6058, V6059, let__17720, V6061)
panic("unreachable")
})

return TailCall5(__e, SymFn(symwhen), tmp17791, V6058, V6059, let__17720, tmp17792)


panic("unreachable")
})

return TailCall6(__e, SymFn(symis_b), V6056, Z6066, V6058, V6059, let__17720, tmp17788)


panic("unreachable")
})

let__17723 := tmp17786
_ = let__17723

tmp17830 := GConsP(__e, let__17722)

var ifres17793 Obj

if True == tmp17830 {
tmp17794 := GHd(__e, let__17722)

tmp17795 := Call2(__e, SymFn(symshen_4lazyderef), tmp17794, V6058)


let__17724 := tmp17795
_ = let__17724

tmp17796 := MakeNative0(func(__e *ControlFlow) Obj {
tmp17797 := GTl(__e, let__17722)

tmp17798 := Call2(__e, SymFn(symshen_4lazyderef), tmp17797, V6058)


let__17726 := tmp17798
_ = let__17726

tmp17799 := MakeNative1(func(__e *ControlFlow, Z6071 Obj) Obj {
return TailCall1(__e, let__17723, Z6071)
panic("unreachable")
})

let__17727 := tmp17799
_ = let__17727

tmp17815 := GConsP(__e, let__17726)

if True == tmp17815 {
tmp17800 := GHd(__e, let__17726)

let__17728 := tmp17800
_ = let__17728

tmp17801 := GTl(__e, let__17726)

tmp17802 := Call2(__e, SymFn(symshen_4lazyderef), tmp17801, V6058)


let__17729 := tmp17802
_ = let__17729

tmp17803 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__17727, let__17728)
panic("unreachable")
})

let__17730 := tmp17803
_ = let__17730

tmp17807 := GEq(__e, let__17729, Nil)

if True == tmp17807 {
return TailCall1(__e, SymFn(symthaw), let__17730)
} else {
tmp17805 := Call1(__e, SymFn(symshen_4pvar_2), let__17729)


if True == tmp17805 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__17729, Nil, V6058, let__17730)
} else {
return False
}


}


} else {
tmp17813 := Call1(__e, SymFn(symshen_4pvar_2), let__17726)


if True == tmp17813 {
tmp17808 := Call1(__e, SymFn(symshen_4newpv), V6058)


let__17731 := tmp17808
_ = let__17731

tmp17809 := GCons(__e, let__17731, Nil)

tmp17810 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__17727, let__17731)
panic("unreachable")
})

tmp17811 := Call4(__e, SymFn(symshen_4bind_b), let__17726, tmp17809, V6058, tmp17810)


return TailCall2(__e, SymFn(symshen_4gc), V6058, tmp17811)


} else {
return False
}


}


panic("unreachable")
})

let__17725 := tmp17796
_ = let__17725

tmp17821 := GEq(__e, let__17724, sym_1_1_6)

var ifres17816 Obj

if True == tmp17821 {
tmp17817 := Call1(__e, SymFn(symthaw), let__17725)


ifres17816 = tmp17817


} else {
tmp17820 := Call1(__e, SymFn(symshen_4pvar_2), let__17724)


var ifres17818 Obj

if True == tmp17820 {
tmp17819 := Call4(__e, SymFn(symshen_4bind_b), let__17724, sym_1_1_6, V6058, let__17725)


ifres17818 = tmp17819


} else {
ifres17818 = False


}

ifres17816 = ifres17818


}

ifres17793 = ifres17816


} else {
tmp17829 := Call1(__e, SymFn(symshen_4pvar_2), let__17722)


var ifres17822 Obj

if True == tmp17829 {
tmp17823 := Call1(__e, SymFn(symshen_4newpv), V6058)


let__17732 := tmp17823
_ = let__17732

tmp17824 := GCons(__e, let__17732, Nil)

tmp17825 := GCons(__e, sym_1_1_6, tmp17824)

tmp17826 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__17723, let__17732)
panic("unreachable")
})

tmp17827 := Call4(__e, SymFn(symshen_4bind_b), let__17722, tmp17825, V6058, tmp17826)


tmp17828 := Call2(__e, SymFn(symshen_4gc), V6058, tmp17827)


ifres17822 = tmp17828


} else {
ifres17822 = False


}

ifres17793 = ifres17822


}

ifres17784 = ifres17793


} else {
ifres17784 = False


}

let__17721 := ifres17784
_ = let__17721

tmp17839 := GEq(__e, let__17721, False)

if True == tmp17839 {
tmp17835 := Call1(__e, SymFn(symshen_4unlocked_2), V6059)


var ifres17832 Obj

if True == tmp17835 {
tmp17833 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp17833

tmp17834 := Call6(__e, SymFn(symis_b), V6056, V6057, V6058, V6059, let__17720, V6061)


ifres17832 = tmp17834


} else {
ifres17832 = False


}

let__17733 := ifres17832
_ = let__17733

tmp17837 := GEq(__e, let__17733, False)

if True == tmp17837 {
return TailCall2(__e, SymFn(symshen_4unlock), V6059, let__17720)
} else {
return let__17733
}


} else {
return let__17721
}


panic("unreachable")
}())
}, 7)

tmp17840 := Call2(__e, ns2_1set, symshen_4variancy_1signature, tmp17782)


_ = tmp17840

tmp17841 := MakeNative(func(__e *ControlFlow) {
V6078 := __e.Get(1)
V6079 := __e.Get(2)
V6080 := __e.Get(3)
V6081 := __e.Get(4)
V6082 := __e.Get(5)
V6083 := __e.Get(6)
V6084 := __e.Get(7)
__e.ReturnDirect(func() Obj {
tmp17845 := Call1(__e, SymFn(symshen_4unlocked_2), V6082)


var ifres17842 Obj

if True == tmp17845 {
tmp17843 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp17843

tmp17844 := Call6(__e, SymFn(symis_b), V6079, V6080, V6081, V6082, V6083, V6084)


ifres17842 = tmp17844


} else {
ifres17842 = False


}

let__17734 := ifres17842
_ = let__17734

tmp17857 := GEq(__e, let__17734, False)

if True == tmp17857 {
tmp17855 := Call1(__e, SymFn(symshen_4unlocked_2), V6082)


if True == tmp17855 {
tmp17846 := Call1(__e, SymFn(symshen_4newpv), V6081)


let__17735 := tmp17846
_ = let__17735

tmp17847 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp17847

tmp17848 := Call2(__e, SymFn(symshen_4deref), V6078, V6081)


tmp17849 := Call3(__e, SymFn(symshen_4app), tmp17848, MakeString(" may create errors\n"), symshen_4a)


tmp17850 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("warning: changing the type of "), tmp17849)

tmp17851 := Call0(__e, SymFn(symstoutput))


tmp17852 := Call2(__e, SymFn(sympr), tmp17850, tmp17851)


tmp17853 := Call6(__e, SymFn(symis), let__17735, tmp17852, V6081, V6082, V6083, V6084)


return TailCall2(__e, SymFn(symshen_4gc), V6081, tmp17853)


} else {
return False
}


} else {
return let__17734
}


panic("unreachable")
}())
}, 7)

tmp17858 := Call2(__e, ns2_1set, symshen_4variants_2, tmp17841)


_ = tmp17858

tmp17859 := MakeNative1(func(__e *ControlFlow, V6087 Obj) Obj {
tmp17860 := Call1(__e, SymFn(symgensym), symB)


let__17736 := tmp17860
_ = let__17736

tmp17861 := Call1(__e, SymFn(symgensym), symL)


let__17737 := tmp17861
_ = let__17737

tmp17862 := Call1(__e, SymFn(symgensym), symKey)


let__17738 := tmp17862
_ = let__17738

tmp17863 := Call1(__e, SymFn(symgensym), symC)


let__17739 := tmp17863
_ = let__17739

tmp17864 := Call1(__e, SymFn(symgensym), symV)


let__17740 := tmp17864
_ = let__17740

tmp17865 := Call1(__e, SymFn(symshen_4extract_1vars), V6087)


let__17741 := tmp17865
_ = let__17741

tmp17866 := Call1(__e, SymFn(symshen_4rcons__form), V6087)


tmp17867 := GCons(__e, let__17739, Nil)

tmp17868 := GCons(__e, let__17738, tmp17867)

tmp17869 := GCons(__e, let__17737, tmp17868)

tmp17870 := GCons(__e, let__17736, tmp17869)

tmp17871 := GCons(__e, tmp17866, tmp17870)

tmp17872 := GCons(__e, let__17740, tmp17871)

tmp17873 := GCons(__e, symis_b, tmp17872)

tmp17874 := Call3(__e, SymFn(symshen_4stpart), let__17741, tmp17873, let__17736)


tmp17875 := GCons(__e, tmp17874, Nil)

tmp17876 := GCons(__e, let__17739, tmp17875)

tmp17877 := GCons(__e, symlambda, tmp17876)

tmp17878 := GCons(__e, tmp17877, Nil)

tmp17879 := GCons(__e, let__17738, tmp17878)

tmp17880 := GCons(__e, symlambda, tmp17879)

tmp17881 := GCons(__e, tmp17880, Nil)

tmp17882 := GCons(__e, let__17737, tmp17881)

tmp17883 := GCons(__e, symlambda, tmp17882)

tmp17884 := GCons(__e, tmp17883, Nil)

tmp17885 := GCons(__e, let__17736, tmp17884)

tmp17886 := GCons(__e, symlambda, tmp17885)

tmp17887 := GCons(__e, tmp17886, Nil)

tmp17888 := GCons(__e, let__17740, tmp17887)

return GCons(__e, symlambda, tmp17888)


panic("unreachable")
})

tmp17889 := Call2(__e, ns2_1set, symshen_4prolog_1abstraction, tmp17859)


_ = tmp17889

tmp17890 := MakeNative1(func(__e *ControlFlow, V6094 Obj) Obj {
tmp17891 := GValue(__e, symshen_4_ddemodulation_1function_d)

let__17742 := tmp17891
_ = let__17742

return TailCall1(__e, let__17742, V6094)


panic("unreachable")
})

return TailCall2(__e, ns2_1set, symshen_4demod, tmp17890)




panic("unreachable")
})

