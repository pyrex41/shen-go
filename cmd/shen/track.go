//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var TrackMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp12799 := MakeNative1(func(__e *ControlFlow, V5892 Obj) Obj {
tmp12800 := Call3(__e, SymFn(symshen_4app), V5892, MakeString(";\n"), symshen_4a)


tmp12801 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("partial function "), tmp12800)

tmp12802 := Call0(__e, SymFn(symstoutput))


tmp12803 := Call2(__e, SymFn(sympr), tmp12801, tmp12802)


_ = tmp12803

tmp12811 := Call1(__e, SymFn(symshen_4tracked_2), V5892)


tmp12812 := GNot(__e, tmp12811)

var ifres12807 Obj

if True == tmp12812 {
tmp12808 := Call3(__e, SymFn(symshen_4app), V5892, MakeString("? "), symshen_4a)


tmp12810 := Call1(__e, SymFn(symy_1or_1n_2), PrimGuard2(__e, symcn, PrimStringConcat, MakeString("track "), tmp12808))


ifres12807 = tmp12810


} else {
ifres12807 = False


}

var ifres12804 Obj

if True == ifres12807 {
tmp12805 := Call1(__e, SymFn(symps), V5892)


tmp12806 := Call1(__e, SymFn(symshen_4track_1function), tmp12805)


ifres12804 = tmp12806


} else {
ifres12804 = symshen_4ok


}

_ = ifres12804

return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("aborted"))


panic("unreachable")
})

tmp12813 := Call2(__e, ns2_1set, symshen_4f_1error, tmp12799)


_ = tmp12813

tmp12814 := MakeNative1(func(__e *ControlFlow, V5893 Obj) Obj {
tmp12815 := GValue(__e, symshen_4_dtracking_d)

return TailCall2(__e, SymFn(symelement_2), V5893, tmp12815)


panic("unreachable")
})

tmp12816 := Call2(__e, ns2_1set, symshen_4tracked_2, tmp12814)


_ = tmp12816

tmp12817 := MakeNative1(func(__e *ControlFlow, V5894 Obj) Obj {
tmp12818 := Call1(__e, SymFn(symps), V5894)


let__12788 := tmp12818
_ = let__12788

return TailCall1(__e, SymFn(symshen_4track_1function), let__12788)


panic("unreachable")
})

tmp12819 := Call2(__e, ns2_1set, symtrack, tmp12817)


_ = tmp12819

tmp12820 := MakeNative1(func(__e *ControlFlow, V5898 Obj) Obj {
tmp12869 := GConsP(__e, V5898)

var ifres12848 Obj

if True == tmp12869 {
tmp12867 := GHd(__e, V5898)

tmp12868 := GEq(__e, symdefun, tmp12867)

var ifres12849 Obj

if True == tmp12868 {
tmp12865 := GTl(__e, V5898)

tmp12866 := GConsP(__e, tmp12865)

var ifres12850 Obj

if True == tmp12866 {
tmp12862 := GTl(__e, V5898)

tmp12863 := GTl(__e, tmp12862)

tmp12864 := GConsP(__e, tmp12863)

var ifres12851 Obj

if True == tmp12864 {
tmp12858 := GTl(__e, V5898)

tmp12859 := GTl(__e, tmp12858)

tmp12860 := GTl(__e, tmp12859)

tmp12861 := GConsP(__e, tmp12860)

var ifres12852 Obj

if True == tmp12861 {
tmp12853 := GTl(__e, V5898)

tmp12854 := GTl(__e, tmp12853)

tmp12855 := GTl(__e, tmp12854)

tmp12856 := GTl(__e, tmp12855)

tmp12857 := GEq(__e, Nil, tmp12856)

ifres12852 = tmp12857


} else {
ifres12852 = False


}

ifres12851 = ifres12852


} else {
ifres12851 = False


}

ifres12850 = ifres12851


} else {
ifres12850 = False


}

ifres12849 = ifres12850


} else {
ifres12849 = False


}

ifres12848 = ifres12849


} else {
ifres12848 = False


}

if True == ifres12848 {
tmp12821 := GTl(__e, V5898)

tmp12822 := GHd(__e, tmp12821)

tmp12823 := GTl(__e, V5898)

tmp12824 := GTl(__e, tmp12823)

tmp12825 := GHd(__e, tmp12824)

tmp12826 := GTl(__e, V5898)

tmp12827 := GHd(__e, tmp12826)

tmp12828 := GTl(__e, V5898)

tmp12829 := GTl(__e, tmp12828)

tmp12830 := GHd(__e, tmp12829)

tmp12831 := GTl(__e, V5898)

tmp12832 := GTl(__e, tmp12831)

tmp12833 := GTl(__e, tmp12832)

tmp12834 := GHd(__e, tmp12833)

tmp12835 := Call3(__e, SymFn(symshen_4insert_1tracking_1code), tmp12827, tmp12830, tmp12834)


tmp12836 := GCons(__e, tmp12835, Nil)

tmp12837 := GCons(__e, tmp12825, tmp12836)

tmp12838 := GCons(__e, tmp12822, tmp12837)

tmp12839 := GCons(__e, symdefun, tmp12838)

let__12789 := tmp12839
_ = let__12789

tmp12840 := Call1(__e, SymFn(symeval_1kl), let__12789)


let__12790 := tmp12840
_ = let__12790

tmp12841 := GTl(__e, V5898)

tmp12842 := GHd(__e, tmp12841)

tmp12843 := GValue(__e, symshen_4_dtracking_d)

tmp12844 := Call2(__e, SymFn(symadjoin), tmp12842, tmp12843)


tmp12845 := PrimGuard2(__e, symset, PrimSet, symshen_4_dtracking_d, tmp12844)

let__12791 := tmp12845
_ = let__12791

tmp12846 := GTl(__e, V5898)

return GHd(__e, tmp12846)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.track-function"))
}


panic("unreachable")
})

tmp12870 := Call2(__e, ns2_1set, symshen_4track_1function, tmp12820)


_ = tmp12870

tmp12871 := MakeNative3(func(__e *ControlFlow, V5902, V5903, V5904 Obj) Obj {
tmp12872 := GCons(__e, symshen_4_dcall_d, Nil)

tmp12873 := GCons(__e, symvalue, tmp12872)

tmp12874 := GCons(__e, MakeInteger(1), Nil)

tmp12875 := GCons(__e, tmp12873, tmp12874)

tmp12876 := GCons(__e, sym_7, tmp12875)

tmp12877 := GCons(__e, tmp12876, Nil)

tmp12878 := GCons(__e, symshen_4_dcall_d, tmp12877)

tmp12879 := GCons(__e, symset, tmp12878)

tmp12880 := GCons(__e, symshen_4_dcall_d, Nil)

tmp12881 := GCons(__e, symvalue, tmp12880)

tmp12882 := Call2(__e, SymFn(symshen_4prolog_1track), V5904, V5903)


tmp12883 := Call1(__e, SymFn(symshen_4cons_1form), tmp12882)


tmp12884 := GCons(__e, tmp12883, Nil)

tmp12885 := GCons(__e, V5902, tmp12884)

tmp12886 := GCons(__e, tmp12881, tmp12885)

tmp12887 := GCons(__e, symshen_4input_1track, tmp12886)

tmp12888 := GCons(__e, symshen_4terpri_1or_1read_1char, Nil)

tmp12889 := GCons(__e, symshen_4_dcall_d, Nil)

tmp12890 := GCons(__e, symvalue, tmp12889)

tmp12891 := GCons(__e, symResult, Nil)

tmp12892 := GCons(__e, V5902, tmp12891)

tmp12893 := GCons(__e, tmp12890, tmp12892)

tmp12894 := GCons(__e, symshen_4output_1track, tmp12893)

tmp12895 := GCons(__e, symshen_4_dcall_d, Nil)

tmp12896 := GCons(__e, symvalue, tmp12895)

tmp12897 := GCons(__e, MakeInteger(1), Nil)

tmp12898 := GCons(__e, tmp12896, tmp12897)

tmp12899 := GCons(__e, sym_1, tmp12898)

tmp12900 := GCons(__e, tmp12899, Nil)

tmp12901 := GCons(__e, symshen_4_dcall_d, tmp12900)

tmp12902 := GCons(__e, symset, tmp12901)

tmp12903 := GCons(__e, symshen_4terpri_1or_1read_1char, Nil)

tmp12904 := GCons(__e, symResult, Nil)

tmp12905 := GCons(__e, tmp12903, tmp12904)

tmp12906 := GCons(__e, symdo, tmp12905)

tmp12907 := GCons(__e, tmp12906, Nil)

tmp12908 := GCons(__e, tmp12902, tmp12907)

tmp12909 := GCons(__e, symdo, tmp12908)

tmp12910 := GCons(__e, tmp12909, Nil)

tmp12911 := GCons(__e, tmp12894, tmp12910)

tmp12912 := GCons(__e, symdo, tmp12911)

tmp12913 := GCons(__e, tmp12912, Nil)

tmp12914 := GCons(__e, V5904, tmp12913)

tmp12915 := GCons(__e, symResult, tmp12914)

tmp12916 := GCons(__e, symlet, tmp12915)

tmp12917 := GCons(__e, tmp12916, Nil)

tmp12918 := GCons(__e, tmp12888, tmp12917)

tmp12919 := GCons(__e, symdo, tmp12918)

tmp12920 := GCons(__e, tmp12919, Nil)

tmp12921 := GCons(__e, tmp12887, tmp12920)

tmp12922 := GCons(__e, symdo, tmp12921)

tmp12923 := GCons(__e, tmp12922, Nil)

tmp12924 := GCons(__e, tmp12879, tmp12923)

return GCons(__e, symdo, tmp12924)


panic("unreachable")
})

tmp12925 := Call2(__e, ns2_1set, symshen_4insert_1tracking_1code, tmp12871)


_ = tmp12925

tmp12926 := MakeNative2(func(__e *ControlFlow, V5905, V5906 Obj) Obj {
tmp12929 := Call2(__e, SymFn(symoccurrences), symshen_4incinfs, V5905)


tmp12930 := GEq(__e, tmp12929, MakeInteger(0))

if True == tmp12930 {
return V5906
} else {
tmp12927 := Call1(__e, SymFn(symshen_4vector_1parameter), V5906)


return TailCall2(__e, SymFn(symshen_4vector_1dereference), V5906, tmp12927)


}


panic("unreachable")
})

tmp12931 := Call2(__e, ns2_1set, symshen_4prolog_1track, tmp12926)


_ = tmp12931

tmp12932 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V5909 := __self1
_ = V5909
tmp12957 := GEq(__e, Nil, V5909)

if True == tmp12957 {
return Nil
} else {
tmp12955 := GConsP(__e, V5909)

var ifres12937 Obj

if True == tmp12955 {
tmp12953 := GTl(__e, V5909)

tmp12954 := GConsP(__e, tmp12953)

var ifres12938 Obj

if True == tmp12954 {
tmp12950 := GTl(__e, V5909)

tmp12951 := GTl(__e, tmp12950)

tmp12952 := GConsP(__e, tmp12951)

var ifres12939 Obj

if True == tmp12952 {
tmp12946 := GTl(__e, V5909)

tmp12947 := GTl(__e, tmp12946)

tmp12948 := GTl(__e, tmp12947)

tmp12949 := GConsP(__e, tmp12948)

var ifres12940 Obj

if True == tmp12949 {
tmp12941 := GTl(__e, V5909)

tmp12942 := GTl(__e, tmp12941)

tmp12943 := GTl(__e, tmp12942)

tmp12944 := GTl(__e, tmp12943)

tmp12945 := GEq(__e, Nil, tmp12944)

ifres12940 = tmp12945


} else {
ifres12940 = False


}

ifres12939 = ifres12940


} else {
ifres12939 = False


}

ifres12938 = ifres12939


} else {
ifres12938 = False


}

ifres12937 = ifres12938


} else {
ifres12937 = False


}

if True == ifres12937 {
return GHd(__e, V5909)
} else {
tmp12935 := GConsP(__e, V5909)

if True == tmp12935 {
tmp12933 := GTl(__e, V5909)

if SymFn(symshen_4vector_1parameter) == __self {
__self1 = tmp12933
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4vector_1parameter), tmp12933)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4vector_1parameter)
}


}


}


panic("unreachable")
})
return __self
})()

tmp12958 := Call2(__e, ns2_1set, symshen_4vector_1parameter, tmp12932)


_ = tmp12958

tmp12959 := MakeNative2(func(__e *ControlFlow, V5912, V5913 Obj) Obj {
tmp12989 := GEq(__e, Nil, V5913)

if True == tmp12989 {
return V5912
} else {
tmp12987 := GConsP(__e, V5912)

var ifres12969 Obj

if True == tmp12987 {
tmp12985 := GTl(__e, V5912)

tmp12986 := GConsP(__e, tmp12985)

var ifres12970 Obj

if True == tmp12986 {
tmp12982 := GTl(__e, V5912)

tmp12983 := GTl(__e, tmp12982)

tmp12984 := GConsP(__e, tmp12983)

var ifres12971 Obj

if True == tmp12984 {
tmp12978 := GTl(__e, V5912)

tmp12979 := GTl(__e, tmp12978)

tmp12980 := GTl(__e, tmp12979)

tmp12981 := GConsP(__e, tmp12980)

var ifres12972 Obj

if True == tmp12981 {
tmp12973 := GTl(__e, V5912)

tmp12974 := GTl(__e, tmp12973)

tmp12975 := GTl(__e, tmp12974)

tmp12976 := GTl(__e, tmp12975)

tmp12977 := GEq(__e, Nil, tmp12976)

ifres12972 = tmp12977


} else {
ifres12972 = False


}

ifres12971 = ifres12972


} else {
ifres12971 = False


}

ifres12970 = ifres12971


} else {
ifres12970 = False


}

ifres12969 = ifres12970


} else {
ifres12969 = False


}

if True == ifres12969 {
return V5912
} else {
tmp12967 := GConsP(__e, V5912)

if True == tmp12967 {
tmp12960 := GHd(__e, V5912)

tmp12961 := GCons(__e, V5913, Nil)

tmp12962 := GCons(__e, tmp12960, tmp12961)

tmp12963 := GCons(__e, symshen_4deref, tmp12962)

tmp12964 := GTl(__e, V5912)

tmp12965 := Call2(__e, SymFn(symshen_4vector_1dereference), tmp12964, V5913)


return GCons(__e, tmp12963, tmp12965)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4vector_1dereference)
}


}


}


panic("unreachable")
})

tmp12990 := Call2(__e, ns2_1set, symshen_4vector_1dereference, tmp12959)


_ = tmp12990

tmp12991 := MakeNative1(func(__e *ControlFlow, V5916 Obj) Obj {
tmp12995 := GEq(__e, sym_7, V5916)

if True == tmp12995 {
return PrimGuard2(__e, symset, PrimSet, symshen_4_dstep_d, True)
} else {
tmp12993 := GEq(__e, sym_1, V5916)

if True == tmp12993 {
return PrimGuard2(__e, symset, PrimSet, symshen_4_dstep_d, False)
} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("step expects a + or a -.\n"))
}


}


panic("unreachable")
})

tmp12996 := Call2(__e, ns2_1set, symstep, tmp12991)


_ = tmp12996

tmp12997 := MakeNative0(func(__e *ControlFlow) Obj {
return GValue(__e, symshen_4_dstep_d)
panic("unreachable")
})

tmp12998 := Call2(__e, ns2_1set, symstep_2, tmp12997)


_ = tmp12998

tmp12999 := MakeNative1(func(__e *ControlFlow, V5919 Obj) Obj {
tmp13003 := GEq(__e, sym_7, V5919)

if True == tmp13003 {
return PrimGuard2(__e, symset, PrimSet, symshen_4_dspy_d, True)
} else {
tmp13001 := GEq(__e, sym_1, V5919)

if True == tmp13001 {
return PrimGuard2(__e, symset, PrimSet, symshen_4_dspy_d, False)
} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("spy expects a + or a -.\n"))
}


}


panic("unreachable")
})

tmp13004 := Call2(__e, ns2_1set, symspy, tmp12999)


_ = tmp13004

tmp13005 := MakeNative0(func(__e *ControlFlow) Obj {
return GValue(__e, symshen_4_dspy_d)
panic("unreachable")
})

tmp13006 := Call2(__e, ns2_1set, symspy_2, tmp13005)


_ = tmp13006

tmp13007 := MakeNative0(func(__e *ControlFlow) Obj {
tmp13011 := GValue(__e, symshen_4_dstep_d)

if True == tmp13011 {
tmp13008 := GValue(__e, sym_dstinput_d)

tmp13009 := PrimGuard1(__e, symread_1byte, PrimReadByte, tmp13008)

return TailCall1(__e, SymFn(symshen_4check_1byte), tmp13009)


} else {
return TailCall1(__e, SymFn(symnl), MakeInteger(1))
}


panic("unreachable")
})

tmp13012 := Call2(__e, ns2_1set, symshen_4terpri_1or_1read_1char, tmp13007)


_ = tmp13012

tmp13013 := MakeNative1(func(__e *ControlFlow, V5922 Obj) Obj {
tmp13015 := GEq(__e, MakeInteger(94), V5922)

if True == tmp13015 {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("aborted"))
} else {
return True
}


panic("unreachable")
})

tmp13016 := Call2(__e, ns2_1set, symshen_4check_1byte, tmp13013)


_ = tmp13016

tmp13017 := MakeNative3(func(__e *ControlFlow, V5923, V5924, V5925 Obj) Obj {
tmp13018 := Call1(__e, SymFn(symshen_4spaces), V5923)


tmp13019 := Call1(__e, SymFn(symshen_4spaces), V5923)


tmp13020 := Call3(__e, SymFn(symshen_4app), tmp13019, MakeString(""), symshen_4a)


tmp13022 := Call3(__e, SymFn(symshen_4app), V5924, PrimGuard2(__e, symcn, PrimStringConcat, MakeString(" \n"), tmp13020), symshen_4a)


tmp13024 := Call3(__e, SymFn(symshen_4app), V5923, PrimGuard2(__e, symcn, PrimStringConcat, MakeString("> Inputs to "), tmp13022), symshen_4a)


tmp13026 := Call3(__e, SymFn(symshen_4app), tmp13018, PrimGuard2(__e, symcn, PrimStringConcat, MakeString("<"), tmp13024), symshen_4a)


tmp13027 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("\n"), tmp13026)

tmp13028 := Call0(__e, SymFn(symstoutput))


tmp13029 := Call2(__e, SymFn(sympr), tmp13027, tmp13028)


_ = tmp13029

return TailCall1(__e, SymFn(symshen_4recursively_1print), V5925)


panic("unreachable")
})

tmp13030 := Call2(__e, ns2_1set, symshen_4input_1track, tmp13017)


_ = tmp13030

tmp13031 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V5928 := __self1
_ = V5928
tmp13041 := GEq(__e, Nil, V5928)

if True == tmp13041 {
tmp13032 := Call0(__e, SymFn(symstoutput))


return TailCall2(__e, SymFn(sympr), MakeString(" ==>"), tmp13032)


} else {
tmp13039 := GConsP(__e, V5928)

if True == tmp13039 {
tmp13033 := GHd(__e, V5928)

tmp13034 := Call1(__e, SymFn(symprint), tmp13033)


_ = tmp13034

tmp13035 := Call0(__e, SymFn(symstoutput))


tmp13036 := Call2(__e, SymFn(sympr), MakeString(", "), tmp13035)


_ = tmp13036

tmp13037 := GTl(__e, V5928)

if SymFn(symshen_4recursively_1print) == __self {
__self1 = tmp13037
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4recursively_1print), tmp13037)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.recursively-print"))
}


}


panic("unreachable")
})
return __self
})()

tmp13042 := Call2(__e, ns2_1set, symshen_4recursively_1print, tmp13031)


_ = tmp13042

tmp13043 := MakeNative1(func(__e *ControlFlow, V5929 Obj) Obj {
tmp13047 := GEq(__e, MakeInteger(0), V5929)

if True == tmp13047 {
return MakeString("")
} else {
tmp13045 := Call1(__e, SymFn(symshen_4spaces), GSub(__e, V5929, MakeInteger(1)))


return PrimGuard2(__e, symcn, PrimStringConcat, MakeString(" "), tmp13045)


}


panic("unreachable")
})

tmp13048 := Call2(__e, ns2_1set, symshen_4spaces, tmp13043)


_ = tmp13048

tmp13049 := MakeNative3(func(__e *ControlFlow, V5930, V5931, V5932 Obj) Obj {
tmp13050 := Call1(__e, SymFn(symshen_4spaces), V5930)


tmp13051 := Call1(__e, SymFn(symshen_4spaces), V5930)


tmp13052 := Call3(__e, SymFn(symshen_4app), V5932, MakeString(""), symshen_4s)


tmp13054 := Call3(__e, SymFn(symshen_4app), tmp13051, PrimGuard2(__e, symcn, PrimStringConcat, MakeString("==> "), tmp13052), symshen_4a)


tmp13056 := Call3(__e, SymFn(symshen_4app), V5931, PrimGuard2(__e, symcn, PrimStringConcat, MakeString(" \n"), tmp13054), symshen_4a)


tmp13058 := Call3(__e, SymFn(symshen_4app), V5930, PrimGuard2(__e, symcn, PrimStringConcat, MakeString("> Output from "), tmp13056), symshen_4a)


tmp13060 := Call3(__e, SymFn(symshen_4app), tmp13050, PrimGuard2(__e, symcn, PrimStringConcat, MakeString("<"), tmp13058), symshen_4a)


tmp13061 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("\n"), tmp13060)

tmp13062 := Call0(__e, SymFn(symstoutput))


return TailCall2(__e, SymFn(sympr), tmp13061, tmp13062)


panic("unreachable")
})

tmp13063 := Call2(__e, ns2_1set, symshen_4output_1track, tmp13049)


_ = tmp13063

tmp13064 := MakeNative1(func(__e *ControlFlow, V5933 Obj) Obj {
tmp13065 := GValue(__e, symshen_4_dtracking_d)

tmp13066 := Call2(__e, SymFn(symremove), V5933, tmp13065)


tmp13067 := PrimGuard2(__e, symset, PrimSet, symshen_4_dtracking_d, tmp13066)

_ = tmp13067

tmp13068 := MakeNative0(func(__e *ControlFlow) Obj {
tmp13069 := Call1(__e, SymFn(symps), V5933)


return TailCall1(__e, SymFn(symeval), tmp13069)


panic("unreachable")
})

tmp13070 := MakeNative1(func(__e *ControlFlow, Z5934 Obj) Obj {
return V5933
panic("unreachable")
})

tmp13071 := Call2(__e, try_1catch, tmp13068, tmp13070)


_ = tmp13071

return V5933


panic("unreachable")
})

tmp13072 := Call2(__e, ns2_1set, symuntrack, tmp13064)


_ = tmp13072

tmp13073 := MakeNative2(func(__e *ControlFlow, V5935, V5936 Obj) Obj {
return TailCall3(__e, SymFn(symshen_4remove_1h), V5935, V5936, Nil)
panic("unreachable")
})

tmp13074 := Call2(__e, ns2_1set, symremove, tmp13073)


_ = tmp13074

tmp13075 := (func() Obj {
var __self Obj
__self = MakeNative3(func(__e *ControlFlow, __self1, __self2, __self3 Obj) Obj {
__selftop:
V5946 := __self1
_ = V5946
V5947 := __self2
_ = V5947
V5948 := __self3
_ = V5948
tmp13089 := GEq(__e, Nil, V5947)

if True == tmp13089 {
return TailCall1(__e, SymFn(symreverse), V5948)
} else {
tmp13087 := GConsP(__e, V5947)

var ifres13084 Obj

if True == tmp13087 {
tmp13085 := GHd(__e, V5947)

tmp13086 := GEq(__e, V5946, tmp13085)

ifres13084 = tmp13086


} else {
ifres13084 = False


}

if True == ifres13084 {
tmp13076 := GHd(__e, V5947)

tmp13077 := GTl(__e, V5947)

if SymFn(symshen_4remove_1h) == __self {
__self1, __self2, __self3 = tmp13076, tmp13077, V5948
__e.Tick()
goto __selftop
}
return TailCall3(__e, SymFn(symshen_4remove_1h), tmp13076, tmp13077, V5948)


} else {
tmp13082 := GConsP(__e, V5947)

if True == tmp13082 {
tmp13078 := GTl(__e, V5947)

tmp13079 := GHd(__e, V5947)

tmp13080 := GCons(__e, tmp13079, V5948)

if SymFn(symshen_4remove_1h) == __self {
__self1, __self2, __self3 = V5946, tmp13078, tmp13080
__e.Tick()
goto __selftop
}
return TailCall3(__e, SymFn(symshen_4remove_1h), V5946, tmp13078, tmp13080)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.remove-h"))
}


}


}


panic("unreachable")
})
return __self
})()

tmp13090 := Call2(__e, ns2_1set, symshen_4remove_1h, tmp13075)


_ = tmp13090

tmp13091 := MakeNative1(func(__e *ControlFlow, V5949 Obj) Obj {
tmp13092 := GValue(__e, symshen_4_dprofiled_d)

tmp13093 := GCons(__e, V5949, tmp13092)

tmp13094 := PrimGuard2(__e, symset, PrimSet, symshen_4_dprofiled_d, tmp13093)

_ = tmp13094

tmp13095 := Call1(__e, SymFn(symps), V5949)


return TailCall1(__e, SymFn(symshen_4profile_1help), tmp13095)


panic("unreachable")
})

tmp13096 := Call2(__e, ns2_1set, symprofile, tmp13091)


_ = tmp13096

tmp13097 := MakeNative1(func(__e *ControlFlow, V5952 Obj) Obj {
tmp13157 := GConsP(__e, V5952)

var ifres13136 Obj

if True == tmp13157 {
tmp13155 := GHd(__e, V5952)

tmp13156 := GEq(__e, symdefun, tmp13155)

var ifres13137 Obj

if True == tmp13156 {
tmp13153 := GTl(__e, V5952)

tmp13154 := GConsP(__e, tmp13153)

var ifres13138 Obj

if True == tmp13154 {
tmp13150 := GTl(__e, V5952)

tmp13151 := GTl(__e, tmp13150)

tmp13152 := GConsP(__e, tmp13151)

var ifres13139 Obj

if True == tmp13152 {
tmp13146 := GTl(__e, V5952)

tmp13147 := GTl(__e, tmp13146)

tmp13148 := GTl(__e, tmp13147)

tmp13149 := GConsP(__e, tmp13148)

var ifres13140 Obj

if True == tmp13149 {
tmp13141 := GTl(__e, V5952)

tmp13142 := GTl(__e, tmp13141)

tmp13143 := GTl(__e, tmp13142)

tmp13144 := GTl(__e, tmp13143)

tmp13145 := GEq(__e, Nil, tmp13144)

ifres13140 = tmp13145


} else {
ifres13140 = False


}

ifres13139 = ifres13140


} else {
ifres13139 = False


}

ifres13138 = ifres13139


} else {
ifres13138 = False


}

ifres13137 = ifres13138


} else {
ifres13137 = False


}

ifres13136 = ifres13137


} else {
ifres13136 = False


}

if True == ifres13136 {
tmp13098 := Call1(__e, SymFn(symgensym), symshen_4f)


let__12792 := tmp13098
_ = let__12792

tmp13099 := GTl(__e, V5952)

tmp13100 := GHd(__e, tmp13099)

tmp13101 := GTl(__e, V5952)

tmp13102 := GTl(__e, tmp13101)

tmp13103 := GHd(__e, tmp13102)

tmp13104 := GTl(__e, V5952)

tmp13105 := GHd(__e, tmp13104)

tmp13106 := GTl(__e, V5952)

tmp13107 := GTl(__e, tmp13106)

tmp13108 := GHd(__e, tmp13107)

tmp13109 := GTl(__e, V5952)

tmp13110 := GTl(__e, tmp13109)

tmp13111 := GHd(__e, tmp13110)

tmp13112 := GCons(__e, let__12792, tmp13111)

tmp13113 := Call3(__e, SymFn(symshen_4profile_1func), tmp13105, tmp13108, tmp13112)


tmp13114 := GCons(__e, tmp13113, Nil)

tmp13115 := GCons(__e, tmp13103, tmp13114)

tmp13116 := GCons(__e, tmp13100, tmp13115)

tmp13117 := GCons(__e, symdefun, tmp13116)

let__12793 := tmp13117
_ = let__12793

tmp13118 := GTl(__e, V5952)

tmp13119 := GTl(__e, tmp13118)

tmp13120 := GHd(__e, tmp13119)

tmp13121 := GTl(__e, V5952)

tmp13122 := GHd(__e, tmp13121)

tmp13123 := GTl(__e, V5952)

tmp13124 := GTl(__e, tmp13123)

tmp13125 := GTl(__e, tmp13124)

tmp13126 := GHd(__e, tmp13125)

tmp13127 := Call3(__e, SymFn(symsubst), let__12792, tmp13122, tmp13126)


tmp13128 := GCons(__e, tmp13127, Nil)

tmp13129 := GCons(__e, tmp13120, tmp13128)

tmp13130 := GCons(__e, let__12792, tmp13129)

tmp13131 := GCons(__e, symdefun, tmp13130)

let__12794 := tmp13131
_ = let__12794

tmp13132 := Call1(__e, SymFn(symeval_1kl), let__12793)


let__12795 := tmp13132
_ = let__12795

tmp13133 := Call1(__e, SymFn(symeval_1kl), let__12794)


let__12796 := tmp13133
_ = let__12796

tmp13134 := GTl(__e, V5952)

return GHd(__e, tmp13134)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("Cannot profile.\n"))
}


panic("unreachable")
})

tmp13158 := Call2(__e, ns2_1set, symshen_4profile_1help, tmp13097)


_ = tmp13158

tmp13159 := MakeNative1(func(__e *ControlFlow, V5958 Obj) Obj {
tmp13160 := GValue(__e, symshen_4_dprofiled_d)

tmp13161 := Call2(__e, SymFn(symremove), V5958, tmp13160)


tmp13162 := PrimGuard2(__e, symset, PrimSet, symshen_4_dprofiled_d, tmp13161)

_ = tmp13162

tmp13163 := MakeNative0(func(__e *ControlFlow) Obj {
tmp13164 := Call1(__e, SymFn(symps), V5958)


return TailCall1(__e, SymFn(symeval), tmp13164)


panic("unreachable")
})

tmp13165 := MakeNative1(func(__e *ControlFlow, Z5959 Obj) Obj {
return V5958
panic("unreachable")
})

return TailCall2(__e, try_1catch, tmp13163, tmp13165)


panic("unreachable")
})

tmp13166 := Call2(__e, ns2_1set, symunprofile, tmp13159)


_ = tmp13166

tmp13167 := MakeNative1(func(__e *ControlFlow, V5960 Obj) Obj {
tmp13168 := GValue(__e, symshen_4_dprofiled_d)

return TailCall2(__e, SymFn(symelement_2), V5960, tmp13168)


panic("unreachable")
})

tmp13169 := Call2(__e, ns2_1set, symshen_4profiled_2, tmp13167)


_ = tmp13169

tmp13170 := MakeNative3(func(__e *ControlFlow, V5961, V5962, V5963 Obj) Obj {
tmp13171 := GCons(__e, symrun, Nil)

tmp13172 := GCons(__e, symget_1time, tmp13171)

tmp13173 := GCons(__e, symrun, Nil)

tmp13174 := GCons(__e, symget_1time, tmp13173)

tmp13175 := GCons(__e, symStart, Nil)

tmp13176 := GCons(__e, tmp13174, tmp13175)

tmp13177 := GCons(__e, sym_1, tmp13176)

tmp13178 := GCons(__e, V5961, Nil)

tmp13179 := GCons(__e, symshen_4get_1profile, tmp13178)

tmp13180 := GCons(__e, symFinish, Nil)

tmp13181 := GCons(__e, tmp13179, tmp13180)

tmp13182 := GCons(__e, sym_7, tmp13181)

tmp13183 := GCons(__e, tmp13182, Nil)

tmp13184 := GCons(__e, V5961, tmp13183)

tmp13185 := GCons(__e, symshen_4put_1profile, tmp13184)

tmp13186 := GCons(__e, symResult, Nil)

tmp13187 := GCons(__e, tmp13185, tmp13186)

tmp13188 := GCons(__e, symRecord, tmp13187)

tmp13189 := GCons(__e, symlet, tmp13188)

tmp13190 := GCons(__e, tmp13189, Nil)

tmp13191 := GCons(__e, tmp13177, tmp13190)

tmp13192 := GCons(__e, symFinish, tmp13191)

tmp13193 := GCons(__e, symlet, tmp13192)

tmp13194 := GCons(__e, tmp13193, Nil)

tmp13195 := GCons(__e, V5963, tmp13194)

tmp13196 := GCons(__e, symResult, tmp13195)

tmp13197 := GCons(__e, symlet, tmp13196)

tmp13198 := GCons(__e, tmp13197, Nil)

tmp13199 := GCons(__e, tmp13172, tmp13198)

tmp13200 := GCons(__e, symStart, tmp13199)

return GCons(__e, symlet, tmp13200)


panic("unreachable")
})

tmp13201 := Call2(__e, ns2_1set, symshen_4profile_1func, tmp13170)


_ = tmp13201

tmp13202 := MakeNative1(func(__e *ControlFlow, V5964 Obj) Obj {
tmp13203 := Call1(__e, SymFn(symshen_4get_1profile), V5964)


let__12797 := tmp13203
_ = let__12797

tmp13204 := Call2(__e, SymFn(symshen_4put_1profile), V5964, MakeInteger(0))


let__12798 := tmp13204
_ = let__12798

return TailCall2(__e, SymFn(sym_8p), V5964, let__12797)


panic("unreachable")
})

tmp13205 := Call2(__e, ns2_1set, symprofile_1results, tmp13202)


_ = tmp13205

tmp13206 := MakeNative1(func(__e *ControlFlow, V5967 Obj) Obj {
tmp13207 := MakeNative0(func(__e *ControlFlow) Obj {
tmp13208 := GValue(__e, sym_dproperty_1vector_d)

return TailCall3(__e, SymFn(symget), V5967, symprofile, tmp13208)


panic("unreachable")
})

tmp13209 := MakeNative1(func(__e *ControlFlow, Z5968 Obj) Obj {
return MakeInteger(0)
panic("unreachable")
})

return TailCall2(__e, try_1catch, tmp13207, tmp13209)


panic("unreachable")
})

tmp13210 := Call2(__e, ns2_1set, symshen_4get_1profile, tmp13206)


_ = tmp13210

tmp13211 := MakeNative2(func(__e *ControlFlow, V5969, V5970 Obj) Obj {
tmp13212 := GValue(__e, sym_dproperty_1vector_d)

return TailCall4(__e, SymFn(symput), V5969, symprofile, V5970, tmp13212)


panic("unreachable")
})

return TailCall2(__e, ns2_1set, symshen_4put_1profile, tmp13211)




panic("unreachable")
})

