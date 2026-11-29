//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var TStarMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp13764 := MakeNative2(func(__e *ControlFlow, V4936, V4937 Obj) Obj {
tmp13765 := Call1(__e, SymFn(symshen_4extract_1vars), V4937)


let__13213 := tmp13765
_ = let__13213

tmp13766 := Call1(__e, SymFn(symshen_4rectify_1type), V4937)


let__13214 := tmp13766
_ = let__13214

tmp13767 := Call1(__e, SymFn(symshen_4curry), V4936)


let__13215 := tmp13767
_ = let__13215

tmp13768 := MakeNative1(func(__e *ControlFlow, Z4941 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z4942 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z4943 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z4944 Obj) Obj {
tmp13769 := Call1(__e, SymFn(symshen_4newpv), Z4941)


let__13216 := tmp13769
_ = let__13216

tmp13770 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp13770

tmp13771 := Call2(__e, SymFn(symshen_4deref), let__13213, Z4941)


tmp13772 := Call1(__e, SymFn(symreceive), tmp13771)


tmp13773 := Call2(__e, SymFn(symshen_4deref), let__13214, Z4941)


tmp13774 := Call1(__e, SymFn(symreceive), tmp13773)


tmp13775 := MakeNative0(func(__e *ControlFlow) Obj {
tmp13776 := Call2(__e, SymFn(symshen_4deref), let__13215, Z4941)


tmp13777 := Call1(__e, SymFn(symreceive), tmp13776)


tmp13778 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall5(__e, SymFn(symreturn), let__13216, Z4941, Z4942, Z4943, Z4944)
panic("unreachable")
})

return TailCall6(__e, SymFn(symshen_4toplevel_1forms), tmp13777, let__13216, Z4941, Z4942, Z4943, tmp13778)


panic("unreachable")
})

tmp13779 := Call(__e, SymFn(symshen_4insert_1prolog_1variables), tmp13772, tmp13774, let__13216, Z4941, Z4942, Z4943, tmp13775)


return TailCall2(__e, SymFn(symshen_4gc), Z4941, tmp13779)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp13780 := Call0(__e, SymFn(symshen_4prolog_1vector))


tmp13781 := Call1(__e, tmp13768, tmp13780)


tmp13782 := Call1(__e, SymFn(symvector), MakeInteger(0))


tmp13783 := Call2(__e, SymFn(sym_8v), MakeInteger(0), tmp13782)


tmp13784 := Call2(__e, SymFn(sym_8v), True, tmp13783)


tmp13785 := Call1(__e, tmp13781, tmp13784)


tmp13786 := Call1(__e, tmp13785, MakeInteger(0))


tmp13787 := MakeNative0(func(__e *ControlFlow) Obj {
return True
panic("unreachable")
})

return TailCall1(__e, tmp13786, tmp13787)


panic("unreachable")
})

tmp13788 := Call2(__e, ns2_1set, symshen_4typecheck, tmp13764)


_ = tmp13788

tmp13789 := MakeNative(func(__e *ControlFlow) {
V4946 := __e.Get(1)
V4947 := __e.Get(2)
V4948 := __e.Get(3)
V4949 := __e.Get(4)
V4950 := __e.Get(5)
V4951 := __e.Get(6)
V4952 := __e.Get(7)
__e.ReturnDirect(func() Obj {
tmp13796 := Call1(__e, SymFn(symshen_4unlocked_2), V4950)


var ifres13790 Obj

if True == tmp13796 {
tmp13791 := Call2(__e, SymFn(symshen_4lazyderef), V4946, V4949)


let__13218 := tmp13791
_ = let__13218

tmp13795 := GEq(__e, let__13218, Nil)

var ifres13792 Obj

if True == tmp13795 {
tmp13793 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp13793

tmp13794 := Call6(__e, SymFn(symis_b), V4947, V4948, V4949, V4950, V4951, V4952)


ifres13792 = tmp13794


} else {
ifres13792 = False


}

ifres13790 = ifres13792


} else {
ifres13790 = False


}

let__13217 := ifres13790
_ = let__13217

tmp13810 := GEq(__e, let__13217, False)

if True == tmp13810 {
tmp13808 := Call1(__e, SymFn(symshen_4unlocked_2), V4950)


if True == tmp13808 {
tmp13797 := Call2(__e, SymFn(symshen_4lazyderef), V4946, V4949)


let__13219 := tmp13797
_ = let__13219

tmp13806 := GConsP(__e, let__13219)

if True == tmp13806 {
tmp13798 := GHd(__e, let__13219)

let__13220 := tmp13798
_ = let__13220

tmp13799 := GTl(__e, let__13219)

let__13221 := tmp13799
_ = let__13221

tmp13800 := Call1(__e, SymFn(symshen_4newpv), V4949)


let__13222 := tmp13800
_ = let__13222

tmp13801 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp13801

tmp13802 := Call2(__e, SymFn(symshen_4deref), let__13222, V4949)


tmp13803 := Call3(__e, SymFn(symsubst), tmp13802, let__13220, V4947)


tmp13804 := Call(__e, SymFn(symshen_4insert_1prolog_1variables), let__13221, tmp13803, V4948, V4949, V4950, V4951, V4952)


return TailCall2(__e, SymFn(symshen_4gc), V4949, tmp13804)


} else {
return False
}


} else {
return False
}


} else {
return let__13217
}


panic("unreachable")
}())
}, 7)

tmp13811 := Call2(__e, ns2_1set, symshen_4insert_1prolog_1variables, tmp13789)


_ = tmp13811

tmp13812 := MakeNative6(func(__e *ControlFlow, V4959, V4960, V4961, V4962, V4963, V4964 Obj) Obj {
let__13223 := GAdd(__e, V4963, MakeInteger(1))
_ = let__13223

tmp13837 := Call1(__e, SymFn(symshen_4unlocked_2), V4962)


var ifres13814 Obj

if True == tmp13837 {
tmp13815 := Call2(__e, SymFn(symshen_4lazyderef), V4959, V4961)


let__13225 := tmp13815
_ = let__13225

tmp13836 := GConsP(__e, let__13225)

var ifres13816 Obj

if True == tmp13836 {
tmp13817 := GHd(__e, let__13225)

tmp13818 := Call2(__e, SymFn(symshen_4lazyderef), tmp13817, V4961)


let__13226 := tmp13818
_ = let__13226

tmp13835 := GEq(__e, let__13226, symdefine)

var ifres13819 Obj

if True == tmp13835 {
tmp13820 := GTl(__e, let__13225)

tmp13821 := Call2(__e, SymFn(symshen_4lazyderef), tmp13820, V4961)


let__13227 := tmp13821
_ = let__13227

tmp13834 := GConsP(__e, let__13227)

var ifres13822 Obj

if True == tmp13834 {
tmp13823 := GHd(__e, let__13227)

let__13228 := tmp13823
_ = let__13228

tmp13824 := GTl(__e, let__13227)

let__13229 := tmp13824
_ = let__13229

tmp13825 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp13825

tmp13826 := Call0(__e, SymFn(symshen_4type_1theory_1enabled_2))


tmp13827 := MakeNative0(func(__e *ControlFlow) Obj {
tmp13828 := MakeNative0(func(__e *ControlFlow) Obj {
tmp13829 := GValue(__e, symshen_4_dspy_d)

tmp13830 := MakeNative0(func(__e *ControlFlow) Obj {
tmp13831 := GCons(__e, let__13228, let__13229)

tmp13832 := GCons(__e, symdefine, tmp13831)

return TailCall6(__e, SymFn(symshen_4t_d), tmp13832, V4960, V4961, V4962, let__13223, V4964)


panic("unreachable")
})

return TailCall6(__e, SymFn(symshen_4signal_1def), tmp13829, let__13228, V4961, V4962, let__13223, tmp13830)


panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V4961, V4962, let__13223, tmp13828)


panic("unreachable")
})

tmp13833 := Call5(__e, SymFn(symwhen), tmp13826, V4961, V4962, let__13223, tmp13827)


ifres13822 = tmp13833


} else {
ifres13822 = False


}

ifres13819 = ifres13822


} else {
ifres13819 = False


}

ifres13816 = ifres13819


} else {
ifres13816 = False


}

ifres13814 = ifres13816


} else {
ifres13814 = False


}

let__13224 := ifres13814
_ = let__13224

tmp13849 := GEq(__e, let__13224, False)

if True == tmp13849 {
tmp13845 := Call1(__e, SymFn(symshen_4unlocked_2), V4962)


var ifres13838 Obj

if True == tmp13845 {
tmp13839 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp13839

tmp13840 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp13841 := GCons(__e, V4960, Nil)

tmp13842 := GCons(__e, tmp13840, tmp13841)

tmp13843 := GCons(__e, V4959, tmp13842)

tmp13844 := Call6(__e, SymFn(symshen_4system_1S), tmp13843, Nil, V4961, V4962, let__13223, V4964)


ifres13838 = tmp13844


} else {
ifres13838 = False


}

let__13230 := ifres13838
_ = let__13230

tmp13847 := GEq(__e, let__13230, False)

if True == tmp13847 {
return TailCall2(__e, SymFn(symshen_4unlock), V4962, let__13223)
} else {
return let__13230
}


} else {
return let__13224
}


panic("unreachable")
})

tmp13850 := Call2(__e, ns2_1set, symshen_4toplevel_1forms, tmp13812)


_ = tmp13850

tmp13851 := MakeNative6(func(__e *ControlFlow, V4973, V4974, V4975, V4976, V4977, V4978 Obj) Obj {
tmp13858 := Call1(__e, SymFn(symshen_4unlocked_2), V4976)


var ifres13852 Obj

if True == tmp13858 {
tmp13853 := Call2(__e, SymFn(symshen_4lazyderef), V4973, V4975)


let__13232 := tmp13853
_ = let__13232

tmp13857 := GEq(__e, let__13232, False)

var ifres13854 Obj

if True == tmp13857 {
tmp13855 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp13855

tmp13856 := Call1(__e, SymFn(symthaw), V4978)


ifres13854 = tmp13856


} else {
ifres13854 = False


}

ifres13852 = ifres13854


} else {
ifres13852 = False


}

let__13231 := ifres13852
_ = let__13231

tmp13873 := GEq(__e, let__13231, False)

if True == tmp13873 {
tmp13871 := Call1(__e, SymFn(symshen_4unlocked_2), V4976)


if True == tmp13871 {
tmp13859 := Call2(__e, SymFn(symshen_4lazyderef), V4973, V4975)


let__13233 := tmp13859
_ = let__13233

tmp13869 := GEq(__e, let__13233, True)

if True == tmp13869 {
tmp13860 := Call1(__e, SymFn(symshen_4newpv), V4975)


let__13234 := tmp13860
_ = let__13234

tmp13861 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp13861

tmp13862 := Call2(__e, SymFn(symshen_4deref), V4974, V4975)


tmp13863 := Call3(__e, SymFn(symshen_4app), tmp13862, MakeString(")\n"), symshen_4a)


tmp13864 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("\ntypechecking (fn "), tmp13863)

tmp13865 := Call0(__e, SymFn(symstoutput))


tmp13866 := Call2(__e, SymFn(sympr), tmp13864, tmp13865)


tmp13867 := Call6(__e, SymFn(symis), let__13234, tmp13866, V4975, V4976, V4977, V4978)


return TailCall2(__e, SymFn(symshen_4gc), V4975, tmp13867)


} else {
return False
}


} else {
return False
}


} else {
return let__13231
}


panic("unreachable")
})

tmp13874 := Call2(__e, ns2_1set, symshen_4signal_1def, tmp13851)


_ = tmp13874

tmp13875 := MakeNative1(func(__e *ControlFlow, V4983 Obj) Obj {
tmp13876 := Call1(__e, SymFn(symshen_4curry_1type), V4983)


return TailCall1(__e, SymFn(symshen_4demodulate), tmp13876)


panic("unreachable")
})

tmp13877 := Call2(__e, ns2_1set, symshen_4rectify_1type, tmp13875)


_ = tmp13877

tmp13878 := MakeNative1(func(__e *ControlFlow, V4984 Obj) Obj {
tmp13879 := MakeNative0(func(__e *ControlFlow) Obj {
tmp13880 := MakeNative1(func(__e *ControlFlow, Z4986 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4demod), Z4986)
panic("unreachable")
})

tmp13881 := Call2(__e, SymFn(symshen_4walk), tmp13880, V4984)


let__13235 := tmp13881
_ = let__13235

tmp13883 := GEq(__e, let__13235, V4984)

if True == tmp13883 {
return V4984
} else {
return TailCall1(__e, SymFn(symshen_4demodulate), let__13235)
}


panic("unreachable")
})

tmp13884 := MakeNative1(func(__e *ControlFlow, Z4987 Obj) Obj {
return V4984
panic("unreachable")
})

return TailCall2(__e, try_1catch, tmp13879, tmp13884)


panic("unreachable")
})

tmp13885 := Call2(__e, ns2_1set, symshen_4demodulate, tmp13878)


_ = tmp13885

tmp13886 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V4988 := __self1
_ = V4988
tmp13992 := GConsP(__e, V4988)

var ifres13970 Obj

if True == tmp13992 {
tmp13990 := GTl(__e, V4988)

tmp13991 := GConsP(__e, tmp13990)

var ifres13971 Obj

if True == tmp13991 {
tmp13987 := GTl(__e, V4988)

tmp13988 := GHd(__e, tmp13987)

tmp13989 := GEq(__e, sym_1_1_6, tmp13988)

var ifres13972 Obj

if True == tmp13989 {
tmp13984 := GTl(__e, V4988)

tmp13985 := GTl(__e, tmp13984)

tmp13986 := GConsP(__e, tmp13985)

var ifres13973 Obj

if True == tmp13986 {
tmp13980 := GTl(__e, V4988)

tmp13981 := GTl(__e, tmp13980)

tmp13982 := GTl(__e, tmp13981)

tmp13983 := GConsP(__e, tmp13982)

var ifres13974 Obj

if True == tmp13983 {
tmp13975 := GTl(__e, V4988)

tmp13976 := GTl(__e, tmp13975)

tmp13977 := GTl(__e, tmp13976)

tmp13978 := GHd(__e, tmp13977)

tmp13979 := GEq(__e, sym_1_1_6, tmp13978)

ifres13974 = tmp13979


} else {
ifres13974 = False


}

ifres13973 = ifres13974


} else {
ifres13973 = False


}

ifres13972 = ifres13973


} else {
ifres13972 = False


}

ifres13971 = ifres13972


} else {
ifres13971 = False


}

ifres13970 = ifres13971


} else {
ifres13970 = False


}

if True == ifres13970 {
tmp13887 := GHd(__e, V4988)

tmp13888 := GTl(__e, V4988)

tmp13889 := GTl(__e, tmp13888)

tmp13890 := GCons(__e, tmp13889, Nil)

tmp13891 := GCons(__e, sym_1_1_6, tmp13890)

tmp13892 := GCons(__e, tmp13887, tmp13891)

if SymFn(symshen_4curry_1type) == __self {
__self1 = tmp13892
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4curry_1type), tmp13892)


} else {
tmp13968 := GConsP(__e, V4988)

var ifres13936 Obj

if True == tmp13968 {
tmp13966 := GHd(__e, V4988)

tmp13967 := GConsP(__e, tmp13966)

var ifres13937 Obj

if True == tmp13967 {
tmp13963 := GHd(__e, V4988)

tmp13964 := GHd(__e, tmp13963)

tmp13965 := GEq(__e, symlist, tmp13964)

var ifres13938 Obj

if True == tmp13965 {
tmp13960 := GHd(__e, V4988)

tmp13961 := GTl(__e, tmp13960)

tmp13962 := GConsP(__e, tmp13961)

var ifres13939 Obj

if True == tmp13962 {
tmp13956 := GHd(__e, V4988)

tmp13957 := GTl(__e, tmp13956)

tmp13958 := GTl(__e, tmp13957)

tmp13959 := GEq(__e, Nil, tmp13958)

var ifres13940 Obj

if True == tmp13959 {
tmp13954 := GTl(__e, V4988)

tmp13955 := GConsP(__e, tmp13954)

var ifres13941 Obj

if True == tmp13955 {
tmp13951 := GTl(__e, V4988)

tmp13952 := GHd(__e, tmp13951)

tmp13953 := GEq(__e, sym_a_a_6, tmp13952)

var ifres13942 Obj

if True == tmp13953 {
tmp13948 := GTl(__e, V4988)

tmp13949 := GTl(__e, tmp13948)

tmp13950 := GConsP(__e, tmp13949)

var ifres13943 Obj

if True == tmp13950 {
tmp13944 := GTl(__e, V4988)

tmp13945 := GTl(__e, tmp13944)

tmp13946 := GTl(__e, tmp13945)

tmp13947 := GEq(__e, Nil, tmp13946)

ifres13943 = tmp13947


} else {
ifres13943 = False


}

ifres13942 = ifres13943


} else {
ifres13942 = False


}

ifres13941 = ifres13942


} else {
ifres13941 = False


}

ifres13940 = ifres13941


} else {
ifres13940 = False


}

ifres13939 = ifres13940


} else {
ifres13939 = False


}

ifres13938 = ifres13939


} else {
ifres13938 = False


}

ifres13937 = ifres13938


} else {
ifres13937 = False


}

ifres13936 = ifres13937


} else {
ifres13936 = False


}

if True == ifres13936 {
tmp13893 := GHd(__e, V4988)

tmp13894 := GHd(__e, V4988)

tmp13895 := GTl(__e, V4988)

tmp13896 := GTl(__e, tmp13895)

tmp13897 := GCons(__e, tmp13894, tmp13896)

tmp13898 := GCons(__e, symstr, tmp13897)

tmp13899 := GCons(__e, tmp13898, Nil)

tmp13900 := GCons(__e, sym_1_1_6, tmp13899)

tmp13901 := GCons(__e, tmp13893, tmp13900)

if SymFn(symshen_4curry_1type) == __self {
__self1 = tmp13901
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4curry_1type), tmp13901)


} else {
tmp13934 := GConsP(__e, V4988)

var ifres13912 Obj

if True == tmp13934 {
tmp13932 := GTl(__e, V4988)

tmp13933 := GConsP(__e, tmp13932)

var ifres13913 Obj

if True == tmp13933 {
tmp13929 := GTl(__e, V4988)

tmp13930 := GHd(__e, tmp13929)

tmp13931 := GEq(__e, sym_d, tmp13930)

var ifres13914 Obj

if True == tmp13931 {
tmp13926 := GTl(__e, V4988)

tmp13927 := GTl(__e, tmp13926)

tmp13928 := GConsP(__e, tmp13927)

var ifres13915 Obj

if True == tmp13928 {
tmp13922 := GTl(__e, V4988)

tmp13923 := GTl(__e, tmp13922)

tmp13924 := GTl(__e, tmp13923)

tmp13925 := GConsP(__e, tmp13924)

var ifres13916 Obj

if True == tmp13925 {
tmp13917 := GTl(__e, V4988)

tmp13918 := GTl(__e, tmp13917)

tmp13919 := GTl(__e, tmp13918)

tmp13920 := GHd(__e, tmp13919)

tmp13921 := GEq(__e, sym_d, tmp13920)

ifres13916 = tmp13921


} else {
ifres13916 = False


}

ifres13915 = ifres13916


} else {
ifres13915 = False


}

ifres13914 = ifres13915


} else {
ifres13914 = False


}

ifres13913 = ifres13914


} else {
ifres13913 = False


}

ifres13912 = ifres13913


} else {
ifres13912 = False


}

if True == ifres13912 {
tmp13902 := GHd(__e, V4988)

tmp13903 := GTl(__e, V4988)

tmp13904 := GTl(__e, tmp13903)

tmp13905 := GCons(__e, tmp13904, Nil)

tmp13906 := GCons(__e, sym_d, tmp13905)

tmp13907 := GCons(__e, tmp13902, tmp13906)

if SymFn(symshen_4curry_1type) == __self {
__self1 = tmp13907
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4curry_1type), tmp13907)


} else {
tmp13910 := GConsP(__e, V4988)

if True == tmp13910 {
tmp13908 := MakeNative1(func(__e *ControlFlow, Z4989 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4curry_1type), Z4989)
panic("unreachable")
})

return TailCall2(__e, SymFn(symmap), tmp13908, V4988)


} else {
return V4988
}


}


}


}


panic("unreachable")
})
return __self
})()

tmp13993 := Call2(__e, ns2_1set, symshen_4curry_1type, tmp13886)


_ = tmp13993

tmp13994 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V4990 := __self1
_ = V4990
tmp14071 := GConsP(__e, V4990)

var ifres14065 Obj

if True == tmp14071 {
tmp14069 := GHd(__e, V4990)

tmp14070 := GEq(__e, symdefine, tmp14069)

var ifres14066 Obj

if True == tmp14070 {
tmp14067 := GTl(__e, V4990)

tmp14068 := GConsP(__e, tmp14067)

ifres14066 = tmp14068


} else {
ifres14066 = False


}

ifres14065 = ifres14066


} else {
ifres14065 = False


}

if True == ifres14065 {
return V4990
} else {
tmp14063 := GConsP(__e, V4990)

var ifres14048 Obj

if True == tmp14063 {
tmp14061 := GHd(__e, V4990)

tmp14062 := GEq(__e, symtype, tmp14061)

var ifres14049 Obj

if True == tmp14062 {
tmp14059 := GTl(__e, V4990)

tmp14060 := GConsP(__e, tmp14059)

var ifres14050 Obj

if True == tmp14060 {
tmp14056 := GTl(__e, V4990)

tmp14057 := GTl(__e, tmp14056)

tmp14058 := GConsP(__e, tmp14057)

var ifres14051 Obj

if True == tmp14058 {
tmp14052 := GTl(__e, V4990)

tmp14053 := GTl(__e, tmp14052)

tmp14054 := GTl(__e, tmp14053)

tmp14055 := GEq(__e, Nil, tmp14054)

ifres14051 = tmp14055


} else {
ifres14051 = False


}

ifres14050 = ifres14051


} else {
ifres14050 = False


}

ifres14049 = ifres14050


} else {
ifres14049 = False


}

ifres14048 = ifres14049


} else {
ifres14048 = False


}

if True == ifres14048 {
tmp13995 := GTl(__e, V4990)

tmp13996 := GHd(__e, tmp13995)

tmp13997 := Call1(__e, SymFn(symshen_4curry), tmp13996)


tmp13998 := GTl(__e, V4990)

tmp13999 := GTl(__e, tmp13998)

tmp14000 := GCons(__e, tmp13997, tmp13999)

return GCons(__e, symtype, tmp14000)


} else {
tmp14046 := GConsP(__e, V4990)

var ifres14043 Obj

if True == tmp14046 {
tmp14044 := GHd(__e, V4990)

tmp14045 := Call1(__e, SymFn(symshen_4special_2), tmp14044)


ifres14043 = tmp14045


} else {
ifres14043 = False


}

if True == ifres14043 {
tmp14001 := GHd(__e, V4990)

tmp14002 := MakeNative1(func(__e *ControlFlow, Z4991 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4curry), Z4991)
panic("unreachable")
})

tmp14003 := GTl(__e, V4990)

tmp14004 := Call2(__e, SymFn(symmap), tmp14002, tmp14003)


return GCons(__e, tmp14001, tmp14004)


} else {
tmp14041 := GConsP(__e, V4990)

var ifres14038 Obj

if True == tmp14041 {
tmp14039 := GHd(__e, V4990)

tmp14040 := Call1(__e, SymFn(symshen_4extraspecial_2), tmp14039)


ifres14038 = tmp14040


} else {
ifres14038 = False


}

if True == ifres14038 {
return V4990
} else {
tmp14036 := GConsP(__e, V4990)

var ifres14029 Obj

if True == tmp14036 {
tmp14034 := GTl(__e, V4990)

tmp14035 := GConsP(__e, tmp14034)

var ifres14030 Obj

if True == tmp14035 {
tmp14031 := GTl(__e, V4990)

tmp14032 := GTl(__e, tmp14031)

tmp14033 := GConsP(__e, tmp14032)

ifres14030 = tmp14033


} else {
ifres14030 = False


}

ifres14029 = ifres14030


} else {
ifres14029 = False


}

if True == ifres14029 {
tmp14005 := GHd(__e, V4990)

tmp14006 := GTl(__e, V4990)

tmp14007 := GHd(__e, tmp14006)

tmp14008 := GCons(__e, tmp14007, Nil)

tmp14009 := GCons(__e, tmp14005, tmp14008)

tmp14010 := GTl(__e, V4990)

tmp14011 := GTl(__e, tmp14010)

tmp14012 := GCons(__e, tmp14009, tmp14011)

if SymFn(symshen_4curry) == __self {
__self1 = tmp14012
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4curry), tmp14012)


} else {
tmp14027 := GConsP(__e, V4990)

var ifres14020 Obj

if True == tmp14027 {
tmp14025 := GTl(__e, V4990)

tmp14026 := GConsP(__e, tmp14025)

var ifres14021 Obj

if True == tmp14026 {
tmp14022 := GTl(__e, V4990)

tmp14023 := GTl(__e, tmp14022)

tmp14024 := GEq(__e, Nil, tmp14023)

ifres14021 = tmp14024


} else {
ifres14021 = False


}

ifres14020 = ifres14021


} else {
ifres14020 = False


}

if True == ifres14020 {
tmp14013 := GHd(__e, V4990)

tmp14014 := Call1(__e, SymFn(symshen_4curry), tmp14013)


tmp14015 := GTl(__e, V4990)

tmp14016 := GHd(__e, tmp14015)

tmp14017 := Call1(__e, SymFn(symshen_4curry), tmp14016)


tmp14018 := GCons(__e, tmp14017, Nil)

return GCons(__e, tmp14014, tmp14018)


} else {
return V4990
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

tmp14072 := Call2(__e, ns2_1set, symshen_4curry, tmp13994)


_ = tmp14072

tmp14073 := MakeNative1(func(__e *ControlFlow, V4992 Obj) Obj {
tmp14074 := GValue(__e, symshen_4_dspecial_d)

return TailCall2(__e, SymFn(symelement_2), V4992, tmp14074)


panic("unreachable")
})

tmp14075 := Call2(__e, ns2_1set, symshen_4special_2, tmp14073)


_ = tmp14075

tmp14076 := MakeNative1(func(__e *ControlFlow, V4993 Obj) Obj {
tmp14077 := GValue(__e, symshen_4_dextraspecial_d)

return TailCall2(__e, SymFn(symelement_2), V4993, tmp14077)


panic("unreachable")
})

tmp14078 := Call2(__e, ns2_1set, symshen_4extraspecial_2, tmp14076)


_ = tmp14078

tmp14079 := MakeNative6(func(__e *ControlFlow, V4994, V4995, V4996, V4997, V4998, V4999 Obj) Obj {
let__13236 := GAdd(__e, V4998, MakeInteger(1))
_ = let__13236

tmp14085 := Call1(__e, SymFn(symshen_4unlocked_2), V4997)


var ifres14081 Obj

if True == tmp14085 {
tmp14082 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14082

tmp14083 := Call0(__e, SymFn(symshen_4maxinfexceeded_2))


tmp14084 := Call5(__e, SymFn(symwhen), tmp14083, V4996, V4997, let__13236, V4999)


ifres14081 = tmp14084


} else {
ifres14081 = False


}

let__13237 := ifres14081
_ = let__13237

tmp14133 := GEq(__e, let__13237, False)

if True == tmp14133 {
tmp14114 := Call1(__e, SymFn(symshen_4unlocked_2), V4997)


var ifres14086 Obj

if True == tmp14114 {
tmp14087 := Call2(__e, SymFn(symshen_4lazyderef), V4994, V4996)


let__13239 := tmp14087
_ = let__13239

tmp14113 := GConsP(__e, let__13239)

var ifres14088 Obj

if True == tmp14113 {
tmp14089 := GHd(__e, let__13239)

let__13240 := tmp14089
_ = let__13240

tmp14090 := GTl(__e, let__13239)

tmp14091 := Call2(__e, SymFn(symshen_4lazyderef), tmp14090, V4996)


let__13241 := tmp14091
_ = let__13241

tmp14112 := GConsP(__e, let__13241)

var ifres14092 Obj

if True == tmp14112 {
tmp14093 := GHd(__e, let__13241)

let__13242 := tmp14093
_ = let__13242

tmp14094 := GTl(__e, let__13241)

tmp14095 := Call2(__e, SymFn(symshen_4lazyderef), tmp14094, V4996)


let__13243 := tmp14095
_ = let__13243

tmp14111 := GConsP(__e, let__13243)

var ifres14096 Obj

if True == tmp14111 {
tmp14097 := GHd(__e, let__13243)

let__13244 := tmp14097
_ = let__13244

tmp14098 := GTl(__e, let__13243)

tmp14099 := Call2(__e, SymFn(symshen_4lazyderef), tmp14098, V4996)


let__13245 := tmp14099
_ = let__13245

tmp14110 := GEq(__e, let__13245, Nil)

var ifres14100 Obj

if True == tmp14110 {
tmp14101 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14101

tmp14102 := Call2(__e, SymFn(symshen_4deref), let__13242, V4996)


tmp14103 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp14104 := GEq(__e, tmp14102, tmp14103)

tmp14105 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14106 := Call0(__e, SymFn(symshen_4type_1theory_1enabled_2))


tmp14107 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14108 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4system_1S_1h), let__13240, let__13244, V4995, V4996, V4997, let__13236, V4999)
return nil
panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V4996, V4997, let__13236, tmp14108)


panic("unreachable")
})

return TailCall5(__e, SymFn(symwhen), tmp14106, V4996, V4997, let__13236, tmp14107)


panic("unreachable")
})

tmp14109 := Call5(__e, SymFn(symwhen), tmp14104, V4996, V4997, let__13236, tmp14105)


ifres14100 = tmp14109


} else {
ifres14100 = False


}

ifres14096 = ifres14100


} else {
ifres14096 = False


}

ifres14092 = ifres14096


} else {
ifres14092 = False


}

ifres14088 = ifres14092


} else {
ifres14088 = False


}

ifres14086 = ifres14088


} else {
ifres14086 = False


}

let__13238 := ifres14086
_ = let__13238

tmp14131 := GEq(__e, let__13238, False)

if True == tmp14131 {
tmp14120 := Call1(__e, SymFn(symshen_4unlocked_2), V4997)


var ifres14115 Obj

if True == tmp14120 {
tmp14116 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14116

tmp14117 := GValue(__e, symshen_4_dspy_d)

tmp14118 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall6(__e, SymFn(symshen_4show), V4994, V4995, V4996, V4997, let__13236, V4999)
panic("unreachable")
})

tmp14119 := Call5(__e, SymFn(symwhen), tmp14117, V4996, V4997, let__13236, tmp14118)


ifres14115 = tmp14119


} else {
ifres14115 = False


}

let__13246 := ifres14115
_ = let__13246

tmp14129 := GEq(__e, let__13246, False)

if True == tmp14129 {
tmp14125 := Call1(__e, SymFn(symshen_4unlocked_2), V4997)


var ifres14121 Obj

if True == tmp14125 {
tmp14122 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14122

tmp14123 := GValue(__e, symshen_4_ddatatypes_d)

tmp14124 := Call(__e, SymFn(symshen_4search_1user_1datatypes), V4994, V4995, tmp14123, V4996, V4997, let__13236, V4999)


ifres14121 = tmp14124


} else {
ifres14121 = False


}

let__13247 := ifres14121
_ = let__13247

tmp14127 := GEq(__e, let__13247, False)

if True == tmp14127 {
return TailCall2(__e, SymFn(symshen_4unlock), V4997, let__13236)
} else {
return let__13247
}


} else {
return let__13246
}


} else {
return let__13238
}


} else {
return let__13237
}


panic("unreachable")
})

tmp14134 := Call2(__e, ns2_1set, symshen_4system_1S, tmp14079)


_ = tmp14134

tmp14135 := MakeNative6(func(__e *ControlFlow, V5018, V5019, V5020, V5021, V5022, V5023 Obj) Obj {
tmp14136 := Call0(__e, SymFn(symshen_4line))


_ = tmp14136

tmp14137 := Call2(__e, SymFn(symshen_4deref), V5018, V5020)


tmp14138 := Call1(__e, SymFn(symshen_4show_1p), tmp14137)


_ = tmp14138

tmp14139 := Call1(__e, SymFn(symnl), MakeInteger(2))


_ = tmp14139

tmp14140 := Call2(__e, SymFn(symshen_4deref), V5019, V5020)


tmp14141 := Call2(__e, SymFn(symshen_4show_1assumptions), tmp14140, MakeInteger(1))


_ = tmp14141

tmp14142 := Call0(__e, SymFn(symshen_4pause_1for_1user))


_ = tmp14142

return False


panic("unreachable")
})

tmp14143 := Call2(__e, ns2_1set, symshen_4show, tmp14135)


_ = tmp14143

tmp14144 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14145 := Call0(__e, SymFn(syminferences))


let__13248 := tmp14145
_ = let__13248

tmp14147 := GEq(__e, MakeInteger(1), let__13248)

var ifres14146 Obj

if True == tmp14147 {
ifres14146 = MakeString("")


} else {
ifres14146 = MakeString("s")


}

tmp14148 := Call3(__e, SymFn(symshen_4app), ifres14146, MakeString(" \n?- "), symshen_4a)


tmp14150 := Call3(__e, SymFn(symshen_4app), let__13248, PrimGuard2(__e, symcn, PrimStringConcat, MakeString(" inference"), tmp14148), symshen_4a)


tmp14151 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("____________________________________________________________ "), tmp14150)

tmp14152 := Call0(__e, SymFn(symstoutput))


return TailCall2(__e, SymFn(sympr), tmp14151, tmp14152)


panic("unreachable")
})

tmp14153 := Call2(__e, ns2_1set, symshen_4line, tmp14144)


_ = tmp14153

tmp14154 := MakeNative1(func(__e *ControlFlow, V5025 Obj) Obj {
tmp14182 := GConsP(__e, V5025)

var ifres14165 Obj

if True == tmp14182 {
tmp14180 := GTl(__e, V5025)

tmp14181 := GConsP(__e, tmp14180)

var ifres14166 Obj

if True == tmp14181 {
tmp14177 := GTl(__e, V5025)

tmp14178 := GTl(__e, tmp14177)

tmp14179 := GConsP(__e, tmp14178)

var ifres14167 Obj

if True == tmp14179 {
tmp14173 := GTl(__e, V5025)

tmp14174 := GTl(__e, tmp14173)

tmp14175 := GTl(__e, tmp14174)

tmp14176 := GEq(__e, Nil, tmp14175)

var ifres14168 Obj

if True == tmp14176 {
tmp14169 := GTl(__e, V5025)

tmp14170 := GHd(__e, tmp14169)

tmp14171 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp14172 := GEq(__e, tmp14170, tmp14171)

ifres14168 = tmp14172


} else {
ifres14168 = False


}

ifres14167 = ifres14168


} else {
ifres14167 = False


}

ifres14166 = ifres14167


} else {
ifres14166 = False


}

ifres14165 = ifres14166


} else {
ifres14165 = False


}

if True == ifres14165 {
tmp14155 := GHd(__e, V5025)

tmp14156 := Call1(__e, SymFn(symshen_4prterm), tmp14155)


_ = tmp14156

tmp14157 := Call0(__e, SymFn(symstoutput))


tmp14158 := Call2(__e, SymFn(sympr), MakeString(" : "), tmp14157)


_ = tmp14158

tmp14159 := GTl(__e, V5025)

tmp14160 := GTl(__e, tmp14159)

tmp14161 := GHd(__e, tmp14160)

tmp14162 := Call3(__e, SymFn(symshen_4app), tmp14161, MakeString(""), symshen_4r)


tmp14163 := Call0(__e, SymFn(symstoutput))


return TailCall2(__e, SymFn(sympr), tmp14162, tmp14163)


} else {
return TailCall1(__e, SymFn(symshen_4prterm), V5025)
}


panic("unreachable")
})

tmp14183 := Call2(__e, ns2_1set, symshen_4show_1p, tmp14154)


_ = tmp14183

tmp14184 := MakeNative1(func(__e *ControlFlow, V5026 Obj) Obj {
tmp14223 := GConsP(__e, V5026)

var ifres14208 Obj

if True == tmp14223 {
tmp14221 := GHd(__e, V5026)

tmp14222 := GEq(__e, symcons, tmp14221)

var ifres14209 Obj

if True == tmp14222 {
tmp14219 := GTl(__e, V5026)

tmp14220 := GConsP(__e, tmp14219)

var ifres14210 Obj

if True == tmp14220 {
tmp14216 := GTl(__e, V5026)

tmp14217 := GTl(__e, tmp14216)

tmp14218 := GConsP(__e, tmp14217)

var ifres14211 Obj

if True == tmp14218 {
tmp14212 := GTl(__e, V5026)

tmp14213 := GTl(__e, tmp14212)

tmp14214 := GTl(__e, tmp14213)

tmp14215 := GEq(__e, Nil, tmp14214)

ifres14211 = tmp14215


} else {
ifres14211 = False


}

ifres14210 = ifres14211


} else {
ifres14210 = False


}

ifres14209 = ifres14210


} else {
ifres14209 = False


}

ifres14208 = ifres14209


} else {
ifres14208 = False


}

if True == ifres14208 {
tmp14185 := Call0(__e, SymFn(symstoutput))


tmp14186 := Call2(__e, SymFn(sympr), MakeString("["), tmp14185)


_ = tmp14186

tmp14187 := GTl(__e, V5026)

tmp14188 := GHd(__e, tmp14187)

tmp14189 := Call1(__e, SymFn(symshen_4prterm), tmp14188)


_ = tmp14189

tmp14190 := GTl(__e, V5026)

tmp14191 := GTl(__e, tmp14190)

tmp14192 := GHd(__e, tmp14191)

tmp14193 := Call1(__e, SymFn(symshen_4prtl), tmp14192)


_ = tmp14193

tmp14194 := Call0(__e, SymFn(symstoutput))


return TailCall2(__e, SymFn(sympr), MakeString("]"), tmp14194)


} else {
tmp14206 := GConsP(__e, V5026)

if True == tmp14206 {
tmp14195 := Call0(__e, SymFn(symstoutput))


tmp14196 := Call2(__e, SymFn(sympr), MakeString("("), tmp14195)


_ = tmp14196

tmp14197 := GHd(__e, V5026)

tmp14198 := Call1(__e, SymFn(symshen_4prterm), tmp14197)


_ = tmp14198

tmp14199 := MakeNative1(func(__e *ControlFlow, Z5027 Obj) Obj {
tmp14200 := Call0(__e, SymFn(symstoutput))


tmp14201 := Call2(__e, SymFn(sympr), MakeString(" "), tmp14200)


_ = tmp14201

return TailCall1(__e, SymFn(symshen_4prterm), Z5027)


panic("unreachable")
})

tmp14202 := GTl(__e, V5026)

tmp14203 := Call2(__e, SymFn(symmap), tmp14199, tmp14202)


_ = tmp14203

tmp14204 := Call0(__e, SymFn(symstoutput))


return TailCall2(__e, SymFn(sympr), MakeString(")"), tmp14204)


} else {
return TailCall1(__e, SymFn(symprint), V5026)
}


}


panic("unreachable")
})

tmp14224 := Call2(__e, ns2_1set, symshen_4prterm, tmp14184)


_ = tmp14224

tmp14225 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V5028 := __self1
_ = V5028
tmp14254 := GEq(__e, Nil, V5028)

if True == tmp14254 {
return MakeString("")
} else {
tmp14252 := GConsP(__e, V5028)

var ifres14237 Obj

if True == tmp14252 {
tmp14250 := GHd(__e, V5028)

tmp14251 := GEq(__e, symcons, tmp14250)

var ifres14238 Obj

if True == tmp14251 {
tmp14248 := GTl(__e, V5028)

tmp14249 := GConsP(__e, tmp14248)

var ifres14239 Obj

if True == tmp14249 {
tmp14245 := GTl(__e, V5028)

tmp14246 := GTl(__e, tmp14245)

tmp14247 := GConsP(__e, tmp14246)

var ifres14240 Obj

if True == tmp14247 {
tmp14241 := GTl(__e, V5028)

tmp14242 := GTl(__e, tmp14241)

tmp14243 := GTl(__e, tmp14242)

tmp14244 := GEq(__e, Nil, tmp14243)

ifres14240 = tmp14244


} else {
ifres14240 = False


}

ifres14239 = ifres14240


} else {
ifres14239 = False


}

ifres14238 = ifres14239


} else {
ifres14238 = False


}

ifres14237 = ifres14238


} else {
ifres14237 = False


}

if True == ifres14237 {
tmp14226 := Call0(__e, SymFn(symstoutput))


tmp14227 := Call2(__e, SymFn(sympr), MakeString(" "), tmp14226)


_ = tmp14227

tmp14228 := GTl(__e, V5028)

tmp14229 := GHd(__e, tmp14228)

tmp14230 := Call1(__e, SymFn(symshen_4prterm), tmp14229)


_ = tmp14230

tmp14231 := GTl(__e, V5028)

tmp14232 := GTl(__e, tmp14231)

tmp14233 := GHd(__e, tmp14232)

if SymFn(symshen_4prtl) == __self {
__self1 = tmp14233
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4prtl), tmp14233)


} else {
tmp14234 := Call0(__e, SymFn(symstoutput))


tmp14235 := Call2(__e, SymFn(sympr), MakeString(" | "), tmp14234)


_ = tmp14235

return TailCall1(__e, SymFn(symshen_4prterm), V5028)


}


}


panic("unreachable")
})
return __self
})()

tmp14255 := Call2(__e, ns2_1set, symshen_4prtl, tmp14225)


_ = tmp14255

tmp14256 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V5035 := __self1
_ = V5035
V5036 := __self2
_ = V5036
tmp14269 := GEq(__e, Nil, V5035)

if True == tmp14269 {
tmp14257 := Call0(__e, SymFn(symstoutput))


return TailCall2(__e, SymFn(sympr), MakeString("\n> "), tmp14257)


} else {
tmp14267 := GConsP(__e, V5035)

if True == tmp14267 {
tmp14258 := Call3(__e, SymFn(symshen_4app), V5036, MakeString(". "), symshen_4a)


tmp14259 := Call0(__e, SymFn(symstoutput))


tmp14260 := Call2(__e, SymFn(sympr), tmp14258, tmp14259)


_ = tmp14260

tmp14261 := GHd(__e, V5035)

tmp14262 := Call1(__e, SymFn(symshen_4show_1p), tmp14261)


_ = tmp14262

tmp14263 := Call1(__e, SymFn(symnl), MakeInteger(1))


_ = tmp14263

tmp14264 := GTl(__e, V5035)

if SymFn(symshen_4show_1assumptions) == __self {
__self1, __self2 = tmp14264, GAdd(__e, V5036, MakeInteger(1))
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4show_1assumptions), tmp14264, GAdd(__e, V5036, MakeInteger(1)))


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.show-assumptions"))
}


}


panic("unreachable")
})
return __self
})()

tmp14270 := Call2(__e, ns2_1set, symshen_4show_1assumptions, tmp14256)


_ = tmp14270

tmp14271 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14272 := Call0(__e, SymFn(symstinput))


tmp14273 := PrimGuard1(__e, symread_1byte, PrimReadByte, tmp14272)

let__13249 := tmp14273
_ = let__13249

tmp14275 := GEq(__e, let__13249, MakeInteger(94))

if True == tmp14275 {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("input aborted\n"))
} else {
return TailCall1(__e, SymFn(symnl), MakeInteger(1))
}


panic("unreachable")
})

tmp14276 := Call2(__e, ns2_1set, symshen_4pause_1for_1user, tmp14271)


_ = tmp14276

tmp14277 := MakeNative0(func(__e *ControlFlow) Obj {
return GValue(__e, symshen_4_dshen_1type_1theory_1enabled_2_d)
panic("unreachable")
})

tmp14278 := Call2(__e, ns2_1set, symshen_4type_1theory_1enabled_2, tmp14277)


_ = tmp14278

tmp14279 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14281 := Call0(__e, SymFn(syminferences))


tmp14282 := GValue(__e, symshen_4_dmaxinferences_d)

if True == GGt(__e, tmp14281, tmp14282) {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("maximum inferences exceeded"))
} else {
return False
}


panic("unreachable")
})

tmp14284 := Call2(__e, ns2_1set, symshen_4maxinfexceeded_2, tmp14279)


_ = tmp14284

tmp14285 := MakeNative(func(__e *ControlFlow) {
V5038 := __e.Get(1)
V5039 := __e.Get(2)
V5040 := __e.Get(3)
V5041 := __e.Get(4)
V5042 := __e.Get(5)
V5043 := __e.Get(6)
V5044 := __e.Get(7)
__e.ReturnDirect(func() Obj {
let__13250 := GAdd(__e, V5043, MakeInteger(1))
_ = let__13250

tmp14296 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14287 Obj

if True == tmp14296 {
tmp14288 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14288

tmp14289 := GValue(__e, symshen_4_dspy_d)

tmp14290 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14291 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp14292 := GCons(__e, V5039, Nil)

tmp14293 := GCons(__e, tmp14291, tmp14292)

tmp14294 := GCons(__e, V5038, tmp14293)

return TailCall6(__e, SymFn(symshen_4show), tmp14294, V5040, V5041, V5042, let__13250, V5044)


panic("unreachable")
})

tmp14295 := Call5(__e, SymFn(symwhen), tmp14289, V5041, V5042, let__13250, tmp14290)


ifres14287 = tmp14295


} else {
ifres14287 = False


}

let__13251 := ifres14287
_ = let__13251

tmp15035 := GEq(__e, let__13251, False)

if True == tmp15035 {
tmp14304 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14297 Obj

if True == tmp14304 {
tmp14298 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14298

tmp14299 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


tmp14300 := GConsP(__e, tmp14299)

tmp14301 := GNot(__e, tmp14300)

tmp14302 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall6(__e, SymFn(symshen_4primitive), V5038, V5039, V5041, V5042, let__13250, V5044)
panic("unreachable")
})

tmp14303 := Call5(__e, SymFn(symwhen), tmp14301, V5041, V5042, let__13250, tmp14302)


ifres14297 = tmp14303


} else {
ifres14297 = False


}

let__13252 := ifres14297
_ = let__13252

tmp15033 := GEq(__e, let__13252, False)

if True == tmp15033 {
tmp14308 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14305 Obj

if True == tmp14308 {
tmp14306 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14306

tmp14307 := Call(__e, SymFn(symshen_4by_1hypothesis), V5038, V5039, V5040, V5041, V5042, let__13250, V5044)


ifres14305 = tmp14307


} else {
ifres14305 = False


}

let__13253 := ifres14305
_ = let__13253

tmp15031 := GEq(__e, let__13253, False)

if True == tmp15031 {
tmp14322 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14309 Obj

if True == tmp14322 {
tmp14310 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13255 := tmp14310
_ = let__13255

tmp14321 := GConsP(__e, let__13255)

var ifres14311 Obj

if True == tmp14321 {
tmp14312 := GHd(__e, let__13255)

let__13256 := tmp14312
_ = let__13256

tmp14313 := GTl(__e, let__13255)

tmp14314 := Call2(__e, SymFn(symshen_4lazyderef), tmp14313, V5041)


let__13257 := tmp14314
_ = let__13257

tmp14320 := GEq(__e, let__13257, Nil)

var ifres14315 Obj

if True == tmp14320 {
tmp14316 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14316

tmp14317 := GCons(__e, V5039, Nil)

tmp14318 := GCons(__e, sym_1_1_6, tmp14317)

tmp14319 := Call6(__e, SymFn(symshen_4lookupsig), let__13256, tmp14318, V5041, V5042, let__13250, V5044)


ifres14315 = tmp14319


} else {
ifres14315 = False


}

ifres14311 = ifres14315


} else {
ifres14311 = False


}

ifres14309 = ifres14311


} else {
ifres14309 = False


}

let__13254 := ifres14309
_ = let__13254

tmp15029 := GEq(__e, let__13254, False)

if True == tmp15029 {
tmp14348 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14323 Obj

if True == tmp14348 {
tmp14324 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13259 := tmp14324
_ = let__13259

tmp14347 := GConsP(__e, let__13259)

var ifres14325 Obj

if True == tmp14347 {
tmp14326 := GHd(__e, let__13259)

tmp14327 := Call2(__e, SymFn(symshen_4lazyderef), tmp14326, V5041)


let__13260 := tmp14327
_ = let__13260

tmp14346 := GEq(__e, let__13260, symfn)

var ifres14328 Obj

if True == tmp14346 {
tmp14329 := GTl(__e, let__13259)

tmp14330 := Call2(__e, SymFn(symshen_4lazyderef), tmp14329, V5041)


let__13261 := tmp14330
_ = let__13261

tmp14345 := GConsP(__e, let__13261)

var ifres14331 Obj

if True == tmp14345 {
tmp14332 := GHd(__e, let__13261)

let__13262 := tmp14332
_ = let__13262

tmp14333 := GTl(__e, let__13261)

tmp14334 := Call2(__e, SymFn(symshen_4lazyderef), tmp14333, V5041)


let__13263 := tmp14334
_ = let__13263

tmp14344 := GEq(__e, let__13263, Nil)

var ifres14335 Obj

if True == tmp14344 {
tmp14336 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14336

tmp14337 := Call2(__e, SymFn(symshen_4deref), let__13262, V5041)


tmp14338 := Call1(__e, SymFn(symarity), tmp14337)


tmp14339 := GEq(__e, tmp14338, MakeInteger(0))

tmp14340 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14341 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14342 := GCons(__e, let__13262, Nil)

__e.TailApply(SymFn(symshen_4system_1S_1h), tmp14342, V5039, V5040, V5041, V5042, let__13250, V5044)
return nil


panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V5041, V5042, let__13250, tmp14341)


panic("unreachable")
})

tmp14343 := Call5(__e, SymFn(symwhen), tmp14339, V5041, V5042, let__13250, tmp14340)


ifres14335 = tmp14343


} else {
ifres14335 = False


}

ifres14331 = ifres14335


} else {
ifres14331 = False


}

ifres14328 = ifres14331


} else {
ifres14328 = False


}

ifres14325 = ifres14328


} else {
ifres14325 = False


}

ifres14323 = ifres14325


} else {
ifres14323 = False


}

let__13258 := ifres14323
_ = let__13258

tmp15027 := GEq(__e, let__13258, False)

if True == tmp15027 {
tmp14368 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14349 Obj

if True == tmp14368 {
tmp14350 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13265 := tmp14350
_ = let__13265

tmp14367 := GConsP(__e, let__13265)

var ifres14351 Obj

if True == tmp14367 {
tmp14352 := GHd(__e, let__13265)

tmp14353 := Call2(__e, SymFn(symshen_4lazyderef), tmp14352, V5041)


let__13266 := tmp14353
_ = let__13266

tmp14366 := GEq(__e, let__13266, symfn)

var ifres14354 Obj

if True == tmp14366 {
tmp14355 := GTl(__e, let__13265)

tmp14356 := Call2(__e, SymFn(symshen_4lazyderef), tmp14355, V5041)


let__13267 := tmp14356
_ = let__13267

tmp14365 := GConsP(__e, let__13267)

var ifres14357 Obj

if True == tmp14365 {
tmp14358 := GHd(__e, let__13267)

let__13268 := tmp14358
_ = let__13268

tmp14359 := GTl(__e, let__13267)

tmp14360 := Call2(__e, SymFn(symshen_4lazyderef), tmp14359, V5041)


let__13269 := tmp14360
_ = let__13269

tmp14364 := GEq(__e, let__13269, Nil)

var ifres14361 Obj

if True == tmp14364 {
tmp14362 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14362

tmp14363 := Call6(__e, SymFn(symshen_4lookupsig), let__13268, V5039, V5041, V5042, let__13250, V5044)


ifres14361 = tmp14363


} else {
ifres14361 = False


}

ifres14357 = ifres14361


} else {
ifres14357 = False


}

ifres14354 = ifres14357


} else {
ifres14354 = False


}

ifres14351 = ifres14354


} else {
ifres14351 = False


}

ifres14349 = ifres14351


} else {
ifres14349 = False


}

let__13264 := ifres14349
_ = let__13264

tmp15025 := GEq(__e, let__13264, False)

if True == tmp15025 {
tmp14395 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14369 Obj

if True == tmp14395 {
tmp14370 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13271 := tmp14370
_ = let__13271

tmp14394 := GConsP(__e, let__13271)

var ifres14371 Obj

if True == tmp14394 {
tmp14372 := GHd(__e, let__13271)

let__13272 := tmp14372
_ = let__13272

tmp14373 := GTl(__e, let__13271)

tmp14374 := Call2(__e, SymFn(symshen_4lazyderef), tmp14373, V5041)


let__13273 := tmp14374
_ = let__13273

tmp14393 := GConsP(__e, let__13273)

var ifres14375 Obj

if True == tmp14393 {
tmp14376 := GHd(__e, let__13273)

let__13274 := tmp14376
_ = let__13274

tmp14377 := GTl(__e, let__13273)

tmp14378 := Call2(__e, SymFn(symshen_4lazyderef), tmp14377, V5041)


let__13275 := tmp14378
_ = let__13275

tmp14392 := GEq(__e, let__13275, Nil)

var ifres14379 Obj

if True == tmp14392 {
tmp14380 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13276 := tmp14380
_ = let__13276

tmp14381 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14381

tmp14382 := Call2(__e, SymFn(symshen_4lazyderef), let__13272, V5041)


tmp14383 := GConsP(__e, tmp14382)

tmp14384 := GNot(__e, tmp14383)

tmp14385 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14386 := GCons(__e, V5039, Nil)

tmp14387 := GCons(__e, sym_1_1_6, tmp14386)

tmp14388 := GCons(__e, let__13276, tmp14387)

tmp14389 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4system_1S_1h), let__13274, let__13276, V5040, V5041, V5042, let__13250, V5044)
return nil
panic("unreachable")
})

return TailCall6(__e, SymFn(symshen_4lookupsig), let__13272, tmp14388, V5041, V5042, let__13250, tmp14389)


panic("unreachable")
})

tmp14390 := Call5(__e, SymFn(symwhen), tmp14384, V5041, V5042, let__13250, tmp14385)


tmp14391 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14390)


ifres14379 = tmp14391


} else {
ifres14379 = False


}

ifres14375 = ifres14379


} else {
ifres14375 = False


}

ifres14371 = ifres14375


} else {
ifres14371 = False


}

ifres14369 = ifres14371


} else {
ifres14369 = False


}

let__13270 := ifres14369
_ = let__13270

tmp15023 := GEq(__e, let__13270, False)

if True == tmp15023 {
tmp14418 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14396 Obj

if True == tmp14418 {
tmp14397 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13278 := tmp14397
_ = let__13278

tmp14417 := GConsP(__e, let__13278)

var ifres14398 Obj

if True == tmp14417 {
tmp14399 := GHd(__e, let__13278)

let__13279 := tmp14399
_ = let__13279

tmp14400 := GTl(__e, let__13278)

tmp14401 := Call2(__e, SymFn(symshen_4lazyderef), tmp14400, V5041)


let__13280 := tmp14401
_ = let__13280

tmp14416 := GConsP(__e, let__13280)

var ifres14402 Obj

if True == tmp14416 {
tmp14403 := GHd(__e, let__13280)

let__13281 := tmp14403
_ = let__13281

tmp14404 := GTl(__e, let__13280)

tmp14405 := Call2(__e, SymFn(symshen_4lazyderef), tmp14404, V5041)


let__13282 := tmp14405
_ = let__13282

tmp14415 := GEq(__e, let__13282, Nil)

var ifres14406 Obj

if True == tmp14415 {
tmp14407 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13283 := tmp14407
_ = let__13283

tmp14408 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14408

tmp14409 := GCons(__e, V5039, Nil)

tmp14410 := GCons(__e, sym_1_1_6, tmp14409)

tmp14411 := GCons(__e, let__13283, tmp14410)

tmp14412 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4system_1S_1h), let__13281, let__13283, V5040, V5041, V5042, let__13250, V5044)
return nil
panic("unreachable")
})

tmp14413 := Call(__e, SymFn(symshen_4system_1S_1h), let__13279, tmp14411, V5040, V5041, V5042, let__13250, tmp14412)


tmp14414 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14413)


ifres14406 = tmp14414


} else {
ifres14406 = False


}

ifres14402 = ifres14406


} else {
ifres14402 = False


}

ifres14398 = ifres14402


} else {
ifres14398 = False


}

ifres14396 = ifres14398


} else {
ifres14396 = False


}

let__13277 := ifres14396
_ = let__13277

tmp15021 := GEq(__e, let__13277, False)

if True == tmp15021 {
tmp14485 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14419 Obj

if True == tmp14485 {
tmp14420 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13285 := tmp14420
_ = let__13285

tmp14484 := GConsP(__e, let__13285)

var ifres14421 Obj

if True == tmp14484 {
tmp14422 := GHd(__e, let__13285)

tmp14423 := Call2(__e, SymFn(symshen_4lazyderef), tmp14422, V5041)


let__13286 := tmp14423
_ = let__13286

tmp14483 := GEq(__e, let__13286, symcons)

var ifres14424 Obj

if True == tmp14483 {
tmp14425 := GTl(__e, let__13285)

tmp14426 := Call2(__e, SymFn(symshen_4lazyderef), tmp14425, V5041)


let__13287 := tmp14426
_ = let__13287

tmp14482 := GConsP(__e, let__13287)

var ifres14427 Obj

if True == tmp14482 {
tmp14428 := GHd(__e, let__13287)

let__13288 := tmp14428
_ = let__13288

tmp14429 := GTl(__e, let__13287)

tmp14430 := Call2(__e, SymFn(symshen_4lazyderef), tmp14429, V5041)


let__13289 := tmp14430
_ = let__13289

tmp14481 := GConsP(__e, let__13289)

var ifres14431 Obj

if True == tmp14481 {
tmp14432 := GHd(__e, let__13289)

let__13290 := tmp14432
_ = let__13290

tmp14433 := GTl(__e, let__13289)

tmp14434 := Call2(__e, SymFn(symshen_4lazyderef), tmp14433, V5041)


let__13291 := tmp14434
_ = let__13291

tmp14480 := GEq(__e, let__13291, Nil)

var ifres14435 Obj

if True == tmp14480 {
tmp14436 := Call2(__e, SymFn(symshen_4lazyderef), V5039, V5041)


let__13292 := tmp14436
_ = let__13292

tmp14437 := MakeNative1(func(__e *ControlFlow, Z5089 Obj) Obj {
tmp14438 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14438

tmp14439 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14440 := GCons(__e, Z5089, Nil)

tmp14441 := GCons(__e, symlist, tmp14440)

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13290, tmp14441, V5040, V5041, V5042, let__13250, V5044)
return nil


panic("unreachable")
})

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13288, Z5089, V5040, V5041, V5042, let__13250, tmp14439)
return nil


panic("unreachable")
})

let__13293 := tmp14437
_ = let__13293

tmp14479 := GConsP(__e, let__13292)

var ifres14442 Obj

if True == tmp14479 {
tmp14443 := GHd(__e, let__13292)

tmp14444 := Call2(__e, SymFn(symshen_4lazyderef), tmp14443, V5041)


let__13294 := tmp14444
_ = let__13294

tmp14445 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14446 := GTl(__e, let__13292)

tmp14447 := Call2(__e, SymFn(symshen_4lazyderef), tmp14446, V5041)


let__13296 := tmp14447
_ = let__13296

tmp14448 := MakeNative1(func(__e *ControlFlow, Z5094 Obj) Obj {
return TailCall1(__e, let__13293, Z5094)
panic("unreachable")
})

let__13297 := tmp14448
_ = let__13297

tmp14464 := GConsP(__e, let__13296)

if True == tmp14464 {
tmp14449 := GHd(__e, let__13296)

let__13298 := tmp14449
_ = let__13298

tmp14450 := GTl(__e, let__13296)

tmp14451 := Call2(__e, SymFn(symshen_4lazyderef), tmp14450, V5041)


let__13299 := tmp14451
_ = let__13299

tmp14452 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13297, let__13298)
panic("unreachable")
})

let__13300 := tmp14452
_ = let__13300

tmp14456 := GEq(__e, let__13299, Nil)

if True == tmp14456 {
return TailCall1(__e, SymFn(symthaw), let__13300)
} else {
tmp14454 := Call1(__e, SymFn(symshen_4pvar_2), let__13299)


if True == tmp14454 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__13299, Nil, V5041, let__13300)
} else {
return False
}


}


} else {
tmp14462 := Call1(__e, SymFn(symshen_4pvar_2), let__13296)


if True == tmp14462 {
tmp14457 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13301 := tmp14457
_ = let__13301

tmp14458 := GCons(__e, let__13301, Nil)

tmp14459 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13297, let__13301)
panic("unreachable")
})

tmp14460 := Call4(__e, SymFn(symshen_4bind_b), let__13296, tmp14458, V5041, tmp14459)


return TailCall2(__e, SymFn(symshen_4gc), V5041, tmp14460)


} else {
return False
}


}


panic("unreachable")
})

let__13295 := tmp14445
_ = let__13295

tmp14470 := GEq(__e, let__13294, symlist)

var ifres14465 Obj

if True == tmp14470 {
tmp14466 := Call1(__e, SymFn(symthaw), let__13295)


ifres14465 = tmp14466


} else {
tmp14469 := Call1(__e, SymFn(symshen_4pvar_2), let__13294)


var ifres14467 Obj

if True == tmp14469 {
tmp14468 := Call4(__e, SymFn(symshen_4bind_b), let__13294, symlist, V5041, let__13295)


ifres14467 = tmp14468


} else {
ifres14467 = False


}

ifres14465 = ifres14467


}

ifres14442 = ifres14465


} else {
tmp14478 := Call1(__e, SymFn(symshen_4pvar_2), let__13292)


var ifres14471 Obj

if True == tmp14478 {
tmp14472 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13302 := tmp14472
_ = let__13302

tmp14473 := GCons(__e, let__13302, Nil)

tmp14474 := GCons(__e, symlist, tmp14473)

tmp14475 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13293, let__13302)
panic("unreachable")
})

tmp14476 := Call4(__e, SymFn(symshen_4bind_b), let__13292, tmp14474, V5041, tmp14475)


tmp14477 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14476)


ifres14471 = tmp14477


} else {
ifres14471 = False


}

ifres14442 = ifres14471


}

ifres14435 = ifres14442


} else {
ifres14435 = False


}

ifres14431 = ifres14435


} else {
ifres14431 = False


}

ifres14427 = ifres14431


} else {
ifres14427 = False


}

ifres14424 = ifres14427


} else {
ifres14424 = False


}

ifres14421 = ifres14424


} else {
ifres14421 = False


}

ifres14419 = ifres14421


} else {
ifres14419 = False


}

let__13284 := ifres14419
_ = let__13284

tmp15019 := GEq(__e, let__13284, False)

if True == tmp15019 {
tmp14569 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14486 Obj

if True == tmp14569 {
tmp14487 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13304 := tmp14487
_ = let__13304

tmp14568 := GConsP(__e, let__13304)

var ifres14488 Obj

if True == tmp14568 {
tmp14489 := GHd(__e, let__13304)

tmp14490 := Call2(__e, SymFn(symshen_4lazyderef), tmp14489, V5041)


let__13305 := tmp14490
_ = let__13305

tmp14567 := GEq(__e, let__13305, sym_8p)

var ifres14491 Obj

if True == tmp14567 {
tmp14492 := GTl(__e, let__13304)

tmp14493 := Call2(__e, SymFn(symshen_4lazyderef), tmp14492, V5041)


let__13306 := tmp14493
_ = let__13306

tmp14566 := GConsP(__e, let__13306)

var ifres14494 Obj

if True == tmp14566 {
tmp14495 := GHd(__e, let__13306)

let__13307 := tmp14495
_ = let__13307

tmp14496 := GTl(__e, let__13306)

tmp14497 := Call2(__e, SymFn(symshen_4lazyderef), tmp14496, V5041)


let__13308 := tmp14497
_ = let__13308

tmp14565 := GConsP(__e, let__13308)

var ifres14498 Obj

if True == tmp14565 {
tmp14499 := GHd(__e, let__13308)

let__13309 := tmp14499
_ = let__13309

tmp14500 := GTl(__e, let__13308)

tmp14501 := Call2(__e, SymFn(symshen_4lazyderef), tmp14500, V5041)


let__13310 := tmp14501
_ = let__13310

tmp14564 := GEq(__e, let__13310, Nil)

var ifres14502 Obj

if True == tmp14564 {
tmp14503 := Call2(__e, SymFn(symshen_4lazyderef), V5039, V5041)


let__13311 := tmp14503
_ = let__13311

tmp14504 := MakeNative1(func(__e *ControlFlow, Z5110 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5111 Obj) Obj {
tmp14505 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14505

tmp14506 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4system_1S_1h), let__13309, Z5111, V5040, V5041, V5042, let__13250, V5044)
return nil
panic("unreachable")
})

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13307, Z5110, V5040, V5041, V5042, let__13250, tmp14506)
return nil


panic("unreachable")
})
panic("unreachable")
})

let__13312 := tmp14504
_ = let__13312

tmp14563 := GConsP(__e, let__13311)

var ifres14507 Obj

if True == tmp14563 {
tmp14508 := GHd(__e, let__13311)

let__13313 := tmp14508
_ = let__13313

tmp14509 := GTl(__e, let__13311)

tmp14510 := Call2(__e, SymFn(symshen_4lazyderef), tmp14509, V5041)


let__13314 := tmp14510
_ = let__13314

tmp14511 := MakeNative1(func(__e *ControlFlow, Z5115 Obj) Obj {
tmp14512 := Call1(__e, let__13312, let__13313)


return TailCall1(__e, tmp14512, Z5115)


panic("unreachable")
})

let__13315 := tmp14511
_ = let__13315

tmp14550 := GConsP(__e, let__13314)

var ifres14513 Obj

if True == tmp14550 {
tmp14514 := GHd(__e, let__13314)

tmp14515 := Call2(__e, SymFn(symshen_4lazyderef), tmp14514, V5041)


let__13316 := tmp14515
_ = let__13316

tmp14516 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14517 := GTl(__e, let__13314)

tmp14518 := Call2(__e, SymFn(symshen_4lazyderef), tmp14517, V5041)


let__13318 := tmp14518
_ = let__13318

tmp14519 := MakeNative1(func(__e *ControlFlow, Z5120 Obj) Obj {
return TailCall1(__e, let__13315, Z5120)
panic("unreachable")
})

let__13319 := tmp14519
_ = let__13319

tmp14535 := GConsP(__e, let__13318)

if True == tmp14535 {
tmp14520 := GHd(__e, let__13318)

let__13320 := tmp14520
_ = let__13320

tmp14521 := GTl(__e, let__13318)

tmp14522 := Call2(__e, SymFn(symshen_4lazyderef), tmp14521, V5041)


let__13321 := tmp14522
_ = let__13321

tmp14523 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13319, let__13320)
panic("unreachable")
})

let__13322 := tmp14523
_ = let__13322

tmp14527 := GEq(__e, let__13321, Nil)

if True == tmp14527 {
return TailCall1(__e, SymFn(symthaw), let__13322)
} else {
tmp14525 := Call1(__e, SymFn(symshen_4pvar_2), let__13321)


if True == tmp14525 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__13321, Nil, V5041, let__13322)
} else {
return False
}


}


} else {
tmp14533 := Call1(__e, SymFn(symshen_4pvar_2), let__13318)


if True == tmp14533 {
tmp14528 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13323 := tmp14528
_ = let__13323

tmp14529 := GCons(__e, let__13323, Nil)

tmp14530 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13319, let__13323)
panic("unreachable")
})

tmp14531 := Call4(__e, SymFn(symshen_4bind_b), let__13318, tmp14529, V5041, tmp14530)


return TailCall2(__e, SymFn(symshen_4gc), V5041, tmp14531)


} else {
return False
}


}


panic("unreachable")
})

let__13317 := tmp14516
_ = let__13317

tmp14541 := GEq(__e, let__13316, sym_d)

var ifres14536 Obj

if True == tmp14541 {
tmp14537 := Call1(__e, SymFn(symthaw), let__13317)


ifres14536 = tmp14537


} else {
tmp14540 := Call1(__e, SymFn(symshen_4pvar_2), let__13316)


var ifres14538 Obj

if True == tmp14540 {
tmp14539 := Call4(__e, SymFn(symshen_4bind_b), let__13316, sym_d, V5041, let__13317)


ifres14538 = tmp14539


} else {
ifres14538 = False


}

ifres14536 = ifres14538


}

ifres14513 = ifres14536


} else {
tmp14549 := Call1(__e, SymFn(symshen_4pvar_2), let__13314)


var ifres14542 Obj

if True == tmp14549 {
tmp14543 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13324 := tmp14543
_ = let__13324

tmp14544 := GCons(__e, let__13324, Nil)

tmp14545 := GCons(__e, sym_d, tmp14544)

tmp14546 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13315, let__13324)
panic("unreachable")
})

tmp14547 := Call4(__e, SymFn(symshen_4bind_b), let__13314, tmp14545, V5041, tmp14546)


tmp14548 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14547)


ifres14542 = tmp14548


} else {
ifres14542 = False


}

ifres14513 = ifres14542


}

ifres14507 = ifres14513


} else {
tmp14562 := Call1(__e, SymFn(symshen_4pvar_2), let__13311)


var ifres14551 Obj

if True == tmp14562 {
tmp14552 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13325 := tmp14552
_ = let__13325

tmp14553 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13326 := tmp14553
_ = let__13326

tmp14554 := GCons(__e, let__13326, Nil)

tmp14555 := GCons(__e, sym_d, tmp14554)

tmp14556 := GCons(__e, let__13325, tmp14555)

tmp14557 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14558 := Call1(__e, let__13312, let__13325)


return TailCall1(__e, tmp14558, let__13326)


panic("unreachable")
})

tmp14559 := Call4(__e, SymFn(symshen_4bind_b), let__13311, tmp14556, V5041, tmp14557)


tmp14560 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14559)


tmp14561 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14560)


ifres14551 = tmp14561


} else {
ifres14551 = False


}

ifres14507 = ifres14551


}

ifres14502 = ifres14507


} else {
ifres14502 = False


}

ifres14498 = ifres14502


} else {
ifres14498 = False


}

ifres14494 = ifres14498


} else {
ifres14494 = False


}

ifres14491 = ifres14494


} else {
ifres14491 = False


}

ifres14488 = ifres14491


} else {
ifres14488 = False


}

ifres14486 = ifres14488


} else {
ifres14486 = False


}

let__13303 := ifres14486
_ = let__13303

tmp15017 := GEq(__e, let__13303, False)

if True == tmp15017 {
tmp14636 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14570 Obj

if True == tmp14636 {
tmp14571 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13328 := tmp14571
_ = let__13328

tmp14635 := GConsP(__e, let__13328)

var ifres14572 Obj

if True == tmp14635 {
tmp14573 := GHd(__e, let__13328)

tmp14574 := Call2(__e, SymFn(symshen_4lazyderef), tmp14573, V5041)


let__13329 := tmp14574
_ = let__13329

tmp14634 := GEq(__e, let__13329, sym_8v)

var ifres14575 Obj

if True == tmp14634 {
tmp14576 := GTl(__e, let__13328)

tmp14577 := Call2(__e, SymFn(symshen_4lazyderef), tmp14576, V5041)


let__13330 := tmp14577
_ = let__13330

tmp14633 := GConsP(__e, let__13330)

var ifres14578 Obj

if True == tmp14633 {
tmp14579 := GHd(__e, let__13330)

let__13331 := tmp14579
_ = let__13331

tmp14580 := GTl(__e, let__13330)

tmp14581 := Call2(__e, SymFn(symshen_4lazyderef), tmp14580, V5041)


let__13332 := tmp14581
_ = let__13332

tmp14632 := GConsP(__e, let__13332)

var ifres14582 Obj

if True == tmp14632 {
tmp14583 := GHd(__e, let__13332)

let__13333 := tmp14583
_ = let__13333

tmp14584 := GTl(__e, let__13332)

tmp14585 := Call2(__e, SymFn(symshen_4lazyderef), tmp14584, V5041)


let__13334 := tmp14585
_ = let__13334

tmp14631 := GEq(__e, let__13334, Nil)

var ifres14586 Obj

if True == tmp14631 {
tmp14587 := Call2(__e, SymFn(symshen_4lazyderef), V5039, V5041)


let__13335 := tmp14587
_ = let__13335

tmp14588 := MakeNative1(func(__e *ControlFlow, Z5138 Obj) Obj {
tmp14589 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14589

tmp14590 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14591 := GCons(__e, Z5138, Nil)

tmp14592 := GCons(__e, symvector, tmp14591)

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13333, tmp14592, V5040, V5041, V5042, let__13250, V5044)
return nil


panic("unreachable")
})

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13331, Z5138, V5040, V5041, V5042, let__13250, tmp14590)
return nil


panic("unreachable")
})

let__13336 := tmp14588
_ = let__13336

tmp14630 := GConsP(__e, let__13335)

var ifres14593 Obj

if True == tmp14630 {
tmp14594 := GHd(__e, let__13335)

tmp14595 := Call2(__e, SymFn(symshen_4lazyderef), tmp14594, V5041)


let__13337 := tmp14595
_ = let__13337

tmp14596 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14597 := GTl(__e, let__13335)

tmp14598 := Call2(__e, SymFn(symshen_4lazyderef), tmp14597, V5041)


let__13339 := tmp14598
_ = let__13339

tmp14599 := MakeNative1(func(__e *ControlFlow, Z5143 Obj) Obj {
return TailCall1(__e, let__13336, Z5143)
panic("unreachable")
})

let__13340 := tmp14599
_ = let__13340

tmp14615 := GConsP(__e, let__13339)

if True == tmp14615 {
tmp14600 := GHd(__e, let__13339)

let__13341 := tmp14600
_ = let__13341

tmp14601 := GTl(__e, let__13339)

tmp14602 := Call2(__e, SymFn(symshen_4lazyderef), tmp14601, V5041)


let__13342 := tmp14602
_ = let__13342

tmp14603 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13340, let__13341)
panic("unreachable")
})

let__13343 := tmp14603
_ = let__13343

tmp14607 := GEq(__e, let__13342, Nil)

if True == tmp14607 {
return TailCall1(__e, SymFn(symthaw), let__13343)
} else {
tmp14605 := Call1(__e, SymFn(symshen_4pvar_2), let__13342)


if True == tmp14605 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__13342, Nil, V5041, let__13343)
} else {
return False
}


}


} else {
tmp14613 := Call1(__e, SymFn(symshen_4pvar_2), let__13339)


if True == tmp14613 {
tmp14608 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13344 := tmp14608
_ = let__13344

tmp14609 := GCons(__e, let__13344, Nil)

tmp14610 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13340, let__13344)
panic("unreachable")
})

tmp14611 := Call4(__e, SymFn(symshen_4bind_b), let__13339, tmp14609, V5041, tmp14610)


return TailCall2(__e, SymFn(symshen_4gc), V5041, tmp14611)


} else {
return False
}


}


panic("unreachable")
})

let__13338 := tmp14596
_ = let__13338

tmp14621 := GEq(__e, let__13337, symvector)

var ifres14616 Obj

if True == tmp14621 {
tmp14617 := Call1(__e, SymFn(symthaw), let__13338)


ifres14616 = tmp14617


} else {
tmp14620 := Call1(__e, SymFn(symshen_4pvar_2), let__13337)


var ifres14618 Obj

if True == tmp14620 {
tmp14619 := Call4(__e, SymFn(symshen_4bind_b), let__13337, symvector, V5041, let__13338)


ifres14618 = tmp14619


} else {
ifres14618 = False


}

ifres14616 = ifres14618


}

ifres14593 = ifres14616


} else {
tmp14629 := Call1(__e, SymFn(symshen_4pvar_2), let__13335)


var ifres14622 Obj

if True == tmp14629 {
tmp14623 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13345 := tmp14623
_ = let__13345

tmp14624 := GCons(__e, let__13345, Nil)

tmp14625 := GCons(__e, symvector, tmp14624)

tmp14626 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13336, let__13345)
panic("unreachable")
})

tmp14627 := Call4(__e, SymFn(symshen_4bind_b), let__13335, tmp14625, V5041, tmp14626)


tmp14628 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14627)


ifres14622 = tmp14628


} else {
ifres14622 = False


}

ifres14593 = ifres14622


}

ifres14586 = ifres14593


} else {
ifres14586 = False


}

ifres14582 = ifres14586


} else {
ifres14582 = False


}

ifres14578 = ifres14582


} else {
ifres14578 = False


}

ifres14575 = ifres14578


} else {
ifres14575 = False


}

ifres14572 = ifres14575


} else {
ifres14572 = False


}

ifres14570 = ifres14572


} else {
ifres14570 = False


}

let__13327 := ifres14570
_ = let__13327

tmp15015 := GEq(__e, let__13327, False)

if True == tmp15015 {
tmp14669 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14637 Obj

if True == tmp14669 {
tmp14638 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13347 := tmp14638
_ = let__13347

tmp14668 := GConsP(__e, let__13347)

var ifres14639 Obj

if True == tmp14668 {
tmp14640 := GHd(__e, let__13347)

tmp14641 := Call2(__e, SymFn(symshen_4lazyderef), tmp14640, V5041)


let__13348 := tmp14641
_ = let__13348

tmp14667 := GEq(__e, let__13348, sym_8s)

var ifres14642 Obj

if True == tmp14667 {
tmp14643 := GTl(__e, let__13347)

tmp14644 := Call2(__e, SymFn(symshen_4lazyderef), tmp14643, V5041)


let__13349 := tmp14644
_ = let__13349

tmp14666 := GConsP(__e, let__13349)

var ifres14645 Obj

if True == tmp14666 {
tmp14646 := GHd(__e, let__13349)

let__13350 := tmp14646
_ = let__13350

tmp14647 := GTl(__e, let__13349)

tmp14648 := Call2(__e, SymFn(symshen_4lazyderef), tmp14647, V5041)


let__13351 := tmp14648
_ = let__13351

tmp14665 := GConsP(__e, let__13351)

var ifres14649 Obj

if True == tmp14665 {
tmp14650 := GHd(__e, let__13351)

let__13352 := tmp14650
_ = let__13352

tmp14651 := GTl(__e, let__13351)

tmp14652 := Call2(__e, SymFn(symshen_4lazyderef), tmp14651, V5041)


let__13353 := tmp14652
_ = let__13353

tmp14664 := GEq(__e, let__13353, Nil)

var ifres14653 Obj

if True == tmp14664 {
tmp14654 := Call2(__e, SymFn(symshen_4lazyderef), V5039, V5041)


let__13354 := tmp14654
_ = let__13354

tmp14655 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14656 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14656

tmp14657 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4system_1S_1h), let__13352, symstring, V5040, V5041, V5042, let__13250, V5044)
return nil
panic("unreachable")
})

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13350, symstring, V5040, V5041, V5042, let__13250, tmp14657)
return nil


panic("unreachable")
})

let__13355 := tmp14655
_ = let__13355

tmp14663 := GEq(__e, let__13354, symstring)

var ifres14658 Obj

if True == tmp14663 {
tmp14659 := Call1(__e, SymFn(symthaw), let__13355)


ifres14658 = tmp14659


} else {
tmp14662 := Call1(__e, SymFn(symshen_4pvar_2), let__13354)


var ifres14660 Obj

if True == tmp14662 {
tmp14661 := Call4(__e, SymFn(symshen_4bind_b), let__13354, symstring, V5041, let__13355)


ifres14660 = tmp14661


} else {
ifres14660 = False


}

ifres14658 = ifres14660


}

ifres14653 = ifres14658


} else {
ifres14653 = False


}

ifres14649 = ifres14653


} else {
ifres14649 = False


}

ifres14645 = ifres14649


} else {
ifres14645 = False


}

ifres14642 = ifres14645


} else {
ifres14642 = False


}

ifres14639 = ifres14642


} else {
ifres14639 = False


}

ifres14637 = ifres14639


} else {
ifres14637 = False


}

let__13346 := ifres14637
_ = let__13346

tmp15013 := GEq(__e, let__13346, False)

if True == tmp15013 {
tmp14769 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14670 Obj

if True == tmp14769 {
tmp14671 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13357 := tmp14671
_ = let__13357

tmp14768 := GConsP(__e, let__13357)

var ifres14672 Obj

if True == tmp14768 {
tmp14673 := GHd(__e, let__13357)

tmp14674 := Call2(__e, SymFn(symshen_4lazyderef), tmp14673, V5041)


let__13358 := tmp14674
_ = let__13358

tmp14767 := GEq(__e, let__13358, symlambda)

var ifres14675 Obj

if True == tmp14767 {
tmp14676 := GTl(__e, let__13357)

tmp14677 := Call2(__e, SymFn(symshen_4lazyderef), tmp14676, V5041)


let__13359 := tmp14677
_ = let__13359

tmp14766 := GConsP(__e, let__13359)

var ifres14678 Obj

if True == tmp14766 {
tmp14679 := GHd(__e, let__13359)

let__13360 := tmp14679
_ = let__13360

tmp14680 := GTl(__e, let__13359)

tmp14681 := Call2(__e, SymFn(symshen_4lazyderef), tmp14680, V5041)


let__13361 := tmp14681
_ = let__13361

tmp14765 := GConsP(__e, let__13361)

var ifres14682 Obj

if True == tmp14765 {
tmp14683 := GHd(__e, let__13361)

let__13362 := tmp14683
_ = let__13362

tmp14684 := GTl(__e, let__13361)

tmp14685 := Call2(__e, SymFn(symshen_4lazyderef), tmp14684, V5041)


let__13363 := tmp14685
_ = let__13363

tmp14764 := GEq(__e, let__13363, Nil)

var ifres14686 Obj

if True == tmp14764 {
tmp14687 := Call2(__e, SymFn(symshen_4lazyderef), V5039, V5041)


let__13364 := tmp14687
_ = let__13364

tmp14688 := MakeNative1(func(__e *ControlFlow, Z5169 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5170 Obj) Obj {
tmp14689 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13366 := tmp14689
_ = let__13366

tmp14690 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13367 := tmp14690
_ = let__13367

tmp14691 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14691

tmp14692 := Call2(__e, SymFn(symshen_4lazyderef), let__13360, V5041)


tmp14693 := Call1(__e, SymFn(symshen_4freshterm), tmp14692)


tmp14694 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14695 := Call2(__e, SymFn(symshen_4lazyderef), let__13360, V5041)


tmp14696 := Call2(__e, SymFn(symshen_4deref), let__13367, V5041)


tmp14697 := Call2(__e, SymFn(symshen_4deref), let__13362, V5041)


tmp14698 := Call3(__e, SymFn(symshen_4beta), tmp14695, tmp14696, tmp14697)


tmp14699 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14700 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp14701 := GCons(__e, Z5169, Nil)

tmp14702 := GCons(__e, tmp14700, tmp14701)

tmp14703 := GCons(__e, let__13367, tmp14702)

tmp14704 := GCons(__e, tmp14703, V5040)

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13366, Z5170, tmp14704, V5041, V5042, let__13250, V5044)
return nil


panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), let__13366, tmp14698, V5041, V5042, let__13250, tmp14699)


panic("unreachable")
})

tmp14705 := Call6(__e, SymFn(symbind), let__13367, tmp14693, V5041, V5042, let__13250, tmp14694)


tmp14706 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14705)


return TailCall2(__e, SymFn(symshen_4gc), V5041, tmp14706)


panic("unreachable")
})
panic("unreachable")
})

let__13365 := tmp14688
_ = let__13365

tmp14763 := GConsP(__e, let__13364)

var ifres14707 Obj

if True == tmp14763 {
tmp14708 := GHd(__e, let__13364)

let__13368 := tmp14708
_ = let__13368

tmp14709 := GTl(__e, let__13364)

tmp14710 := Call2(__e, SymFn(symshen_4lazyderef), tmp14709, V5041)


let__13369 := tmp14710
_ = let__13369

tmp14711 := MakeNative1(func(__e *ControlFlow, Z5176 Obj) Obj {
tmp14712 := Call1(__e, let__13365, let__13368)


return TailCall1(__e, tmp14712, Z5176)


panic("unreachable")
})

let__13370 := tmp14711
_ = let__13370

tmp14750 := GConsP(__e, let__13369)

var ifres14713 Obj

if True == tmp14750 {
tmp14714 := GHd(__e, let__13369)

tmp14715 := Call2(__e, SymFn(symshen_4lazyderef), tmp14714, V5041)


let__13371 := tmp14715
_ = let__13371

tmp14716 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14717 := GTl(__e, let__13369)

tmp14718 := Call2(__e, SymFn(symshen_4lazyderef), tmp14717, V5041)


let__13373 := tmp14718
_ = let__13373

tmp14719 := MakeNative1(func(__e *ControlFlow, Z5181 Obj) Obj {
return TailCall1(__e, let__13370, Z5181)
panic("unreachable")
})

let__13374 := tmp14719
_ = let__13374

tmp14735 := GConsP(__e, let__13373)

if True == tmp14735 {
tmp14720 := GHd(__e, let__13373)

let__13375 := tmp14720
_ = let__13375

tmp14721 := GTl(__e, let__13373)

tmp14722 := Call2(__e, SymFn(symshen_4lazyderef), tmp14721, V5041)


let__13376 := tmp14722
_ = let__13376

tmp14723 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13374, let__13375)
panic("unreachable")
})

let__13377 := tmp14723
_ = let__13377

tmp14727 := GEq(__e, let__13376, Nil)

if True == tmp14727 {
return TailCall1(__e, SymFn(symthaw), let__13377)
} else {
tmp14725 := Call1(__e, SymFn(symshen_4pvar_2), let__13376)


if True == tmp14725 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__13376, Nil, V5041, let__13377)
} else {
return False
}


}


} else {
tmp14733 := Call1(__e, SymFn(symshen_4pvar_2), let__13373)


if True == tmp14733 {
tmp14728 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13378 := tmp14728
_ = let__13378

tmp14729 := GCons(__e, let__13378, Nil)

tmp14730 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13374, let__13378)
panic("unreachable")
})

tmp14731 := Call4(__e, SymFn(symshen_4bind_b), let__13373, tmp14729, V5041, tmp14730)


return TailCall2(__e, SymFn(symshen_4gc), V5041, tmp14731)


} else {
return False
}


}


panic("unreachable")
})

let__13372 := tmp14716
_ = let__13372

tmp14741 := GEq(__e, let__13371, sym_1_1_6)

var ifres14736 Obj

if True == tmp14741 {
tmp14737 := Call1(__e, SymFn(symthaw), let__13372)


ifres14736 = tmp14737


} else {
tmp14740 := Call1(__e, SymFn(symshen_4pvar_2), let__13371)


var ifres14738 Obj

if True == tmp14740 {
tmp14739 := Call4(__e, SymFn(symshen_4bind_b), let__13371, sym_1_1_6, V5041, let__13372)


ifres14738 = tmp14739


} else {
ifres14738 = False


}

ifres14736 = ifres14738


}

ifres14713 = ifres14736


} else {
tmp14749 := Call1(__e, SymFn(symshen_4pvar_2), let__13369)


var ifres14742 Obj

if True == tmp14749 {
tmp14743 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13379 := tmp14743
_ = let__13379

tmp14744 := GCons(__e, let__13379, Nil)

tmp14745 := GCons(__e, sym_1_1_6, tmp14744)

tmp14746 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13370, let__13379)
panic("unreachable")
})

tmp14747 := Call4(__e, SymFn(symshen_4bind_b), let__13369, tmp14745, V5041, tmp14746)


tmp14748 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14747)


ifres14742 = tmp14748


} else {
ifres14742 = False


}

ifres14713 = ifres14742


}

ifres14707 = ifres14713


} else {
tmp14762 := Call1(__e, SymFn(symshen_4pvar_2), let__13364)


var ifres14751 Obj

if True == tmp14762 {
tmp14752 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13380 := tmp14752
_ = let__13380

tmp14753 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13381 := tmp14753
_ = let__13381

tmp14754 := GCons(__e, let__13381, Nil)

tmp14755 := GCons(__e, sym_1_1_6, tmp14754)

tmp14756 := GCons(__e, let__13380, tmp14755)

tmp14757 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14758 := Call1(__e, let__13365, let__13380)


return TailCall1(__e, tmp14758, let__13381)


panic("unreachable")
})

tmp14759 := Call4(__e, SymFn(symshen_4bind_b), let__13364, tmp14756, V5041, tmp14757)


tmp14760 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14759)


tmp14761 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14760)


ifres14751 = tmp14761


} else {
ifres14751 = False


}

ifres14707 = ifres14751


}

ifres14686 = ifres14707


} else {
ifres14686 = False


}

ifres14682 = ifres14686


} else {
ifres14682 = False


}

ifres14678 = ifres14682


} else {
ifres14678 = False


}

ifres14675 = ifres14678


} else {
ifres14675 = False


}

ifres14672 = ifres14675


} else {
ifres14672 = False


}

ifres14670 = ifres14672


} else {
ifres14670 = False


}

let__13356 := ifres14670
_ = let__13356

tmp15011 := GEq(__e, let__13356, False)

if True == tmp15011 {
tmp14819 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14770 Obj

if True == tmp14819 {
tmp14771 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13383 := tmp14771
_ = let__13383

tmp14818 := GConsP(__e, let__13383)

var ifres14772 Obj

if True == tmp14818 {
tmp14773 := GHd(__e, let__13383)

tmp14774 := Call2(__e, SymFn(symshen_4lazyderef), tmp14773, V5041)


let__13384 := tmp14774
_ = let__13384

tmp14817 := GEq(__e, let__13384, symlet)

var ifres14775 Obj

if True == tmp14817 {
tmp14776 := GTl(__e, let__13383)

tmp14777 := Call2(__e, SymFn(symshen_4lazyderef), tmp14776, V5041)


let__13385 := tmp14777
_ = let__13385

tmp14816 := GConsP(__e, let__13385)

var ifres14778 Obj

if True == tmp14816 {
tmp14779 := GHd(__e, let__13385)

let__13386 := tmp14779
_ = let__13386

tmp14780 := GTl(__e, let__13385)

tmp14781 := Call2(__e, SymFn(symshen_4lazyderef), tmp14780, V5041)


let__13387 := tmp14781
_ = let__13387

tmp14815 := GConsP(__e, let__13387)

var ifres14782 Obj

if True == tmp14815 {
tmp14783 := GHd(__e, let__13387)

let__13388 := tmp14783
_ = let__13388

tmp14784 := GTl(__e, let__13387)

tmp14785 := Call2(__e, SymFn(symshen_4lazyderef), tmp14784, V5041)


let__13389 := tmp14785
_ = let__13389

tmp14814 := GConsP(__e, let__13389)

var ifres14786 Obj

if True == tmp14814 {
tmp14787 := GHd(__e, let__13389)

let__13390 := tmp14787
_ = let__13390

tmp14788 := GTl(__e, let__13389)

tmp14789 := Call2(__e, SymFn(symshen_4lazyderef), tmp14788, V5041)


let__13391 := tmp14789
_ = let__13391

tmp14813 := GEq(__e, let__13391, Nil)

var ifres14790 Obj

if True == tmp14813 {
tmp14791 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13392 := tmp14791
_ = let__13392

tmp14792 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13393 := tmp14792
_ = let__13393

tmp14793 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13394 := tmp14793
_ = let__13394

tmp14794 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14794

tmp14795 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14796 := Call2(__e, SymFn(symshen_4lazyderef), let__13386, V5041)


tmp14797 := Call1(__e, SymFn(symshen_4freshterm), tmp14796)


tmp14798 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14799 := Call2(__e, SymFn(symshen_4lazyderef), let__13386, V5041)


tmp14800 := Call2(__e, SymFn(symshen_4lazyderef), let__13393, V5041)


tmp14801 := Call2(__e, SymFn(symshen_4lazyderef), let__13390, V5041)


tmp14802 := Call3(__e, SymFn(symshen_4beta), tmp14799, tmp14800, tmp14801)


tmp14803 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14804 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp14805 := GCons(__e, let__13394, Nil)

tmp14806 := GCons(__e, tmp14804, tmp14805)

tmp14807 := GCons(__e, let__13393, tmp14806)

tmp14808 := GCons(__e, tmp14807, V5040)

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13392, V5039, tmp14808, V5041, V5042, let__13250, V5044)
return nil


panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), let__13392, tmp14802, V5041, V5042, let__13250, tmp14803)


panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), let__13393, tmp14797, V5041, V5042, let__13250, tmp14798)


panic("unreachable")
})

tmp14809 := Call(__e, SymFn(symshen_4system_1S_1h), let__13388, let__13394, V5040, V5041, V5042, let__13250, tmp14795)


tmp14810 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14809)


tmp14811 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14810)


tmp14812 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14811)


ifres14790 = tmp14812


} else {
ifres14790 = False


}

ifres14786 = ifres14790


} else {
ifres14786 = False


}

ifres14782 = ifres14786


} else {
ifres14782 = False


}

ifres14778 = ifres14782


} else {
ifres14778 = False


}

ifres14775 = ifres14778


} else {
ifres14775 = False


}

ifres14772 = ifres14775


} else {
ifres14772 = False


}

ifres14770 = ifres14772


} else {
ifres14770 = False


}

let__13382 := ifres14770
_ = let__13382

tmp15009 := GEq(__e, let__13382, False)

if True == tmp15009 {
tmp14889 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14820 Obj

if True == tmp14889 {
tmp14821 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13396 := tmp14821
_ = let__13396

tmp14888 := GConsP(__e, let__13396)

var ifres14822 Obj

if True == tmp14888 {
tmp14823 := GHd(__e, let__13396)

tmp14824 := Call2(__e, SymFn(symshen_4lazyderef), tmp14823, V5041)


let__13397 := tmp14824
_ = let__13397

tmp14887 := GEq(__e, let__13397, symopen)

var ifres14825 Obj

if True == tmp14887 {
tmp14826 := GTl(__e, let__13396)

tmp14827 := Call2(__e, SymFn(symshen_4lazyderef), tmp14826, V5041)


let__13398 := tmp14827
_ = let__13398

tmp14886 := GConsP(__e, let__13398)

var ifres14828 Obj

if True == tmp14886 {
tmp14829 := GHd(__e, let__13398)

let__13399 := tmp14829
_ = let__13399

tmp14830 := GTl(__e, let__13398)

tmp14831 := Call2(__e, SymFn(symshen_4lazyderef), tmp14830, V5041)


let__13400 := tmp14831
_ = let__13400

tmp14885 := GConsP(__e, let__13400)

var ifres14832 Obj

if True == tmp14885 {
tmp14833 := GHd(__e, let__13400)

let__13401 := tmp14833
_ = let__13401

tmp14834 := GTl(__e, let__13400)

tmp14835 := Call2(__e, SymFn(symshen_4lazyderef), tmp14834, V5041)


let__13402 := tmp14835
_ = let__13402

tmp14884 := GEq(__e, let__13402, Nil)

var ifres14836 Obj

if True == tmp14884 {
tmp14837 := Call2(__e, SymFn(symshen_4lazyderef), V5039, V5041)


let__13403 := tmp14837
_ = let__13403

tmp14838 := MakeNative1(func(__e *ControlFlow, Z5212 Obj) Obj {
tmp14839 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14839

tmp14840 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14841 := Call2(__e, SymFn(symshen_4lazyderef), Z5212, V5041)


tmp14842 := GCons(__e, symout, Nil)

tmp14843 := GCons(__e, symin, tmp14842)

tmp14844 := Call2(__e, SymFn(symelement_2), tmp14841, tmp14843)


tmp14845 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4system_1S_1h), let__13399, symstring, V5040, V5041, V5042, let__13250, V5044)
return nil
panic("unreachable")
})

return TailCall5(__e, SymFn(symwhen), tmp14844, V5041, V5042, let__13250, tmp14845)


panic("unreachable")
})

return TailCall6(__e, SymFn(symis_b), let__13401, Z5212, V5041, V5042, let__13250, tmp14840)


panic("unreachable")
})

let__13404 := tmp14838
_ = let__13404

tmp14883 := GConsP(__e, let__13403)

var ifres14846 Obj

if True == tmp14883 {
tmp14847 := GHd(__e, let__13403)

tmp14848 := Call2(__e, SymFn(symshen_4lazyderef), tmp14847, V5041)


let__13405 := tmp14848
_ = let__13405

tmp14849 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14850 := GTl(__e, let__13403)

tmp14851 := Call2(__e, SymFn(symshen_4lazyderef), tmp14850, V5041)


let__13407 := tmp14851
_ = let__13407

tmp14852 := MakeNative1(func(__e *ControlFlow, Z5217 Obj) Obj {
return TailCall1(__e, let__13404, Z5217)
panic("unreachable")
})

let__13408 := tmp14852
_ = let__13408

tmp14868 := GConsP(__e, let__13407)

if True == tmp14868 {
tmp14853 := GHd(__e, let__13407)

let__13409 := tmp14853
_ = let__13409

tmp14854 := GTl(__e, let__13407)

tmp14855 := Call2(__e, SymFn(symshen_4lazyderef), tmp14854, V5041)


let__13410 := tmp14855
_ = let__13410

tmp14856 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13408, let__13409)
panic("unreachable")
})

let__13411 := tmp14856
_ = let__13411

tmp14860 := GEq(__e, let__13410, Nil)

if True == tmp14860 {
return TailCall1(__e, SymFn(symthaw), let__13411)
} else {
tmp14858 := Call1(__e, SymFn(symshen_4pvar_2), let__13410)


if True == tmp14858 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__13410, Nil, V5041, let__13411)
} else {
return False
}


}


} else {
tmp14866 := Call1(__e, SymFn(symshen_4pvar_2), let__13407)


if True == tmp14866 {
tmp14861 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13412 := tmp14861
_ = let__13412

tmp14862 := GCons(__e, let__13412, Nil)

tmp14863 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13408, let__13412)
panic("unreachable")
})

tmp14864 := Call4(__e, SymFn(symshen_4bind_b), let__13407, tmp14862, V5041, tmp14863)


return TailCall2(__e, SymFn(symshen_4gc), V5041, tmp14864)


} else {
return False
}


}


panic("unreachable")
})

let__13406 := tmp14849
_ = let__13406

tmp14874 := GEq(__e, let__13405, symstream)

var ifres14869 Obj

if True == tmp14874 {
tmp14870 := Call1(__e, SymFn(symthaw), let__13406)


ifres14869 = tmp14870


} else {
tmp14873 := Call1(__e, SymFn(symshen_4pvar_2), let__13405)


var ifres14871 Obj

if True == tmp14873 {
tmp14872 := Call4(__e, SymFn(symshen_4bind_b), let__13405, symstream, V5041, let__13406)


ifres14871 = tmp14872


} else {
ifres14871 = False


}

ifres14869 = ifres14871


}

ifres14846 = ifres14869


} else {
tmp14882 := Call1(__e, SymFn(symshen_4pvar_2), let__13403)


var ifres14875 Obj

if True == tmp14882 {
tmp14876 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13413 := tmp14876
_ = let__13413

tmp14877 := GCons(__e, let__13413, Nil)

tmp14878 := GCons(__e, symstream, tmp14877)

tmp14879 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13404, let__13413)
panic("unreachable")
})

tmp14880 := Call4(__e, SymFn(symshen_4bind_b), let__13403, tmp14878, V5041, tmp14879)


tmp14881 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14880)


ifres14875 = tmp14881


} else {
ifres14875 = False


}

ifres14846 = ifres14875


}

ifres14836 = ifres14846


} else {
ifres14836 = False


}

ifres14832 = ifres14836


} else {
ifres14832 = False


}

ifres14828 = ifres14832


} else {
ifres14828 = False


}

ifres14825 = ifres14828


} else {
ifres14825 = False


}

ifres14822 = ifres14825


} else {
ifres14822 = False


}

ifres14820 = ifres14822


} else {
ifres14820 = False


}

let__13395 := ifres14820
_ = let__13395

tmp15007 := GEq(__e, let__13395, False)

if True == tmp15007 {
tmp14918 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14890 Obj

if True == tmp14918 {
tmp14891 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13415 := tmp14891
_ = let__13415

tmp14917 := GConsP(__e, let__13415)

var ifres14892 Obj

if True == tmp14917 {
tmp14893 := GHd(__e, let__13415)

tmp14894 := Call2(__e, SymFn(symshen_4lazyderef), tmp14893, V5041)


let__13416 := tmp14894
_ = let__13416

tmp14916 := GEq(__e, let__13416, symtype)

var ifres14895 Obj

if True == tmp14916 {
tmp14896 := GTl(__e, let__13415)

tmp14897 := Call2(__e, SymFn(symshen_4lazyderef), tmp14896, V5041)


let__13417 := tmp14897
_ = let__13417

tmp14915 := GConsP(__e, let__13417)

var ifres14898 Obj

if True == tmp14915 {
tmp14899 := GHd(__e, let__13417)

let__13418 := tmp14899
_ = let__13418

tmp14900 := GTl(__e, let__13417)

tmp14901 := Call2(__e, SymFn(symshen_4lazyderef), tmp14900, V5041)


let__13419 := tmp14901
_ = let__13419

tmp14914 := GConsP(__e, let__13419)

var ifres14902 Obj

if True == tmp14914 {
tmp14903 := GHd(__e, let__13419)

let__13420 := tmp14903
_ = let__13420

tmp14904 := GTl(__e, let__13419)

tmp14905 := Call2(__e, SymFn(symshen_4lazyderef), tmp14904, V5041)


let__13421 := tmp14905
_ = let__13421

tmp14913 := GEq(__e, let__13421, Nil)

var ifres14906 Obj

if True == tmp14913 {
tmp14907 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14907

tmp14908 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14909 := Call2(__e, SymFn(symshen_4deref), let__13420, V5041)


tmp14910 := Call1(__e, SymFn(symshen_4rectify_1type), tmp14909)


tmp14911 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4system_1S_1h), let__13418, V5039, V5040, V5041, V5042, let__13250, V5044)
return nil
panic("unreachable")
})

return TailCall6(__e, SymFn(symis_b), tmp14910, V5039, V5041, V5042, let__13250, tmp14911)


panic("unreachable")
})

tmp14912 := Call4(__e, SymFn(symshen_4cut), V5041, V5042, let__13250, tmp14908)


ifres14906 = tmp14912


} else {
ifres14906 = False


}

ifres14902 = ifres14906


} else {
ifres14902 = False


}

ifres14898 = ifres14902


} else {
ifres14898 = False


}

ifres14895 = ifres14898


} else {
ifres14895 = False


}

ifres14892 = ifres14895


} else {
ifres14892 = False


}

ifres14890 = ifres14892


} else {
ifres14890 = False


}

let__13414 := ifres14890
_ = let__13414

tmp15005 := GEq(__e, let__13414, False)

if True == tmp15005 {
tmp14949 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14919 Obj

if True == tmp14949 {
tmp14920 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13423 := tmp14920
_ = let__13423

tmp14948 := GConsP(__e, let__13423)

var ifres14921 Obj

if True == tmp14948 {
tmp14922 := GHd(__e, let__13423)

tmp14923 := Call2(__e, SymFn(symshen_4lazyderef), tmp14922, V5041)


let__13424 := tmp14923
_ = let__13424

tmp14947 := GEq(__e, let__13424, symshen_4input_1h_7)

var ifres14924 Obj

if True == tmp14947 {
tmp14925 := GTl(__e, let__13423)

tmp14926 := Call2(__e, SymFn(symshen_4lazyderef), tmp14925, V5041)


let__13425 := tmp14926
_ = let__13425

tmp14946 := GConsP(__e, let__13425)

var ifres14927 Obj

if True == tmp14946 {
tmp14928 := GHd(__e, let__13425)

let__13426 := tmp14928
_ = let__13426

tmp14929 := GTl(__e, let__13425)

tmp14930 := Call2(__e, SymFn(symshen_4lazyderef), tmp14929, V5041)


let__13427 := tmp14930
_ = let__13427

tmp14945 := GConsP(__e, let__13427)

var ifres14931 Obj

if True == tmp14945 {
tmp14932 := GHd(__e, let__13427)

let__13428 := tmp14932
_ = let__13428

tmp14933 := GTl(__e, let__13427)

tmp14934 := Call2(__e, SymFn(symshen_4lazyderef), tmp14933, V5041)


let__13429 := tmp14934
_ = let__13429

tmp14944 := GEq(__e, let__13429, Nil)

var ifres14935 Obj

if True == tmp14944 {
tmp14936 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14936

tmp14937 := Call2(__e, SymFn(symshen_4deref), let__13426, V5041)


tmp14938 := Call1(__e, SymFn(symshen_4rdecons), tmp14937)


tmp14939 := Call1(__e, SymFn(symshen_4rectify_1type), tmp14938)


tmp14940 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14941 := GCons(__e, symin, Nil)

tmp14942 := GCons(__e, symstream, tmp14941)

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13428, tmp14942, V5040, V5041, V5042, let__13250, V5044)
return nil


panic("unreachable")
})

tmp14943 := Call6(__e, SymFn(symis), V5039, tmp14939, V5041, V5042, let__13250, tmp14940)


ifres14935 = tmp14943


} else {
ifres14935 = False


}

ifres14931 = ifres14935


} else {
ifres14931 = False


}

ifres14927 = ifres14931


} else {
ifres14927 = False


}

ifres14924 = ifres14927


} else {
ifres14924 = False


}

ifres14921 = ifres14924


} else {
ifres14921 = False


}

ifres14919 = ifres14921


} else {
ifres14919 = False


}

let__13422 := ifres14919
_ = let__13422

tmp15003 := GEq(__e, let__13422, False)

if True == tmp15003 {
tmp14978 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14950 Obj

if True == tmp14978 {
tmp14951 := Call2(__e, SymFn(symshen_4lazyderef), V5038, V5041)


let__13431 := tmp14951
_ = let__13431

tmp14977 := GConsP(__e, let__13431)

var ifres14952 Obj

if True == tmp14977 {
tmp14953 := GHd(__e, let__13431)

tmp14954 := Call2(__e, SymFn(symshen_4lazyderef), tmp14953, V5041)


let__13432 := tmp14954
_ = let__13432

tmp14976 := GEq(__e, let__13432, symset)

var ifres14955 Obj

if True == tmp14976 {
tmp14956 := GTl(__e, let__13431)

tmp14957 := Call2(__e, SymFn(symshen_4lazyderef), tmp14956, V5041)


let__13433 := tmp14957
_ = let__13433

tmp14975 := GConsP(__e, let__13433)

var ifres14958 Obj

if True == tmp14975 {
tmp14959 := GHd(__e, let__13433)

let__13434 := tmp14959
_ = let__13434

tmp14960 := GTl(__e, let__13433)

tmp14961 := Call2(__e, SymFn(symshen_4lazyderef), tmp14960, V5041)


let__13435 := tmp14961
_ = let__13435

tmp14974 := GConsP(__e, let__13435)

var ifres14962 Obj

if True == tmp14974 {
tmp14963 := GHd(__e, let__13435)

let__13436 := tmp14963
_ = let__13436

tmp14964 := GTl(__e, let__13435)

tmp14965 := Call2(__e, SymFn(symshen_4lazyderef), tmp14964, V5041)


let__13437 := tmp14965
_ = let__13437

tmp14973 := GEq(__e, let__13437, Nil)

var ifres14966 Obj

if True == tmp14973 {
tmp14967 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14967

tmp14968 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14969 := GCons(__e, let__13434, Nil)

tmp14970 := GCons(__e, symvalue, tmp14969)

tmp14971 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4system_1S_1h), let__13436, V5039, V5040, V5041, V5042, let__13250, V5044)
return nil
panic("unreachable")
})

__e.TailApply(SymFn(symshen_4system_1S_1h), tmp14970, V5039, V5040, V5041, V5042, let__13250, tmp14971)
return nil


panic("unreachable")
})

tmp14972 := Call(__e, SymFn(symshen_4system_1S_1h), let__13434, symsymbol, V5040, V5041, V5042, let__13250, tmp14968)


ifres14966 = tmp14972


} else {
ifres14966 = False


}

ifres14962 = ifres14966


} else {
ifres14962 = False


}

ifres14958 = ifres14962


} else {
ifres14958 = False


}

ifres14955 = ifres14958


} else {
ifres14955 = False


}

ifres14952 = ifres14955


} else {
ifres14952 = False


}

ifres14950 = ifres14952


} else {
ifres14950 = False


}

let__13430 := ifres14950
_ = let__13430

tmp15001 := GEq(__e, let__13430, False)

if True == tmp15001 {
tmp14986 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14979 Obj

if True == tmp14986 {
tmp14980 := Call1(__e, SymFn(symshen_4newpv), V5041)


let__13439 := tmp14980
_ = let__13439

tmp14981 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14981

tmp14982 := MakeNative0(func(__e *ControlFlow) Obj {
tmp14983 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4system_1S_1h), V5038, V5039, let__13439, V5041, V5042, let__13250, V5044)
return nil
panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V5041, V5042, let__13250, tmp14983)


panic("unreachable")
})

tmp14984 := Call(__e, SymFn(symshen_4l_1rules), V5040, let__13439, False, V5041, V5042, let__13250, tmp14982)


tmp14985 := Call2(__e, SymFn(symshen_4gc), V5041, tmp14984)


ifres14979 = tmp14985


} else {
ifres14979 = False


}

let__13438 := ifres14979
_ = let__13438

tmp14999 := GEq(__e, let__13438, False)

if True == tmp14999 {
tmp14995 := Call1(__e, SymFn(symshen_4unlocked_2), V5042)


var ifres14987 Obj

if True == tmp14995 {
tmp14988 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp14988

tmp14989 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp14990 := GCons(__e, V5039, Nil)

tmp14991 := GCons(__e, tmp14989, tmp14990)

tmp14992 := GCons(__e, V5038, tmp14991)

tmp14993 := GValue(__e, symshen_4_ddatatypes_d)

tmp14994 := Call(__e, SymFn(symshen_4search_1user_1datatypes), tmp14992, V5040, tmp14993, V5041, V5042, let__13250, V5044)


ifres14987 = tmp14994


} else {
ifres14987 = False


}

let__13440 := ifres14987
_ = let__13440

tmp14997 := GEq(__e, let__13440, False)

if True == tmp14997 {
return TailCall2(__e, SymFn(symshen_4unlock), V5042, let__13250)
} else {
return let__13440
}


} else {
return let__13438
}


} else {
return let__13430
}


} else {
return let__13422
}


} else {
return let__13414
}


} else {
return let__13395
}


} else {
return let__13382
}


} else {
return let__13356
}


} else {
return let__13346
}


} else {
return let__13327
}


} else {
return let__13303
}


} else {
return let__13284
}


} else {
return let__13277
}


} else {
return let__13270
}


} else {
return let__13264
}


} else {
return let__13258
}


} else {
return let__13254
}


} else {
return let__13253
}


} else {
return let__13252
}


} else {
return let__13251
}


panic("unreachable")
}())
}, 7)

tmp15036 := Call2(__e, ns2_1set, symshen_4system_1S_1h, tmp14285)


_ = tmp15036

tmp15037 := MakeNative1(func(__e *ControlFlow, V5250 Obj) Obj {
tmp15067 := GConsP(__e, V5250)

var ifres15052 Obj

if True == tmp15067 {
tmp15065 := GHd(__e, V5250)

tmp15066 := GEq(__e, symcons, tmp15065)

var ifres15053 Obj

if True == tmp15066 {
tmp15063 := GTl(__e, V5250)

tmp15064 := GConsP(__e, tmp15063)

var ifres15054 Obj

if True == tmp15064 {
tmp15060 := GTl(__e, V5250)

tmp15061 := GTl(__e, tmp15060)

tmp15062 := GConsP(__e, tmp15061)

var ifres15055 Obj

if True == tmp15062 {
tmp15056 := GTl(__e, V5250)

tmp15057 := GTl(__e, tmp15056)

tmp15058 := GTl(__e, tmp15057)

tmp15059 := GEq(__e, Nil, tmp15058)

ifres15055 = tmp15059


} else {
ifres15055 = False


}

ifres15054 = ifres15055


} else {
ifres15054 = False


}

ifres15053 = ifres15054


} else {
ifres15053 = False


}

ifres15052 = ifres15053


} else {
ifres15052 = False


}

if True == ifres15052 {
tmp15038 := GTl(__e, V5250)

tmp15039 := GHd(__e, tmp15038)

tmp15040 := Call1(__e, SymFn(symshen_4rdecons), tmp15039)


tmp15041 := GTl(__e, V5250)

tmp15042 := GTl(__e, tmp15041)

tmp15043 := GHd(__e, tmp15042)

tmp15044 := Call1(__e, SymFn(symshen_4rdecons), tmp15043)


return GCons(__e, tmp15040, tmp15044)


} else {
tmp15050 := GConsP(__e, V5250)

if True == tmp15050 {
tmp15045 := GHd(__e, V5250)

tmp15046 := Call1(__e, SymFn(symshen_4rdecons), tmp15045)


tmp15047 := GTl(__e, V5250)

tmp15048 := Call1(__e, SymFn(symshen_4rdecons), tmp15047)


return GCons(__e, tmp15046, tmp15048)


} else {
return V5250
}


}


panic("unreachable")
})

tmp15068 := Call2(__e, ns2_1set, symshen_4rdecons, tmp15037)


_ = tmp15068

tmp15069 := MakeNative6(func(__e *ControlFlow, V5251, V5252, V5253, V5254, V5255, V5256 Obj) Obj {
tmp15082 := Call1(__e, SymFn(symshen_4unlocked_2), V5254)


var ifres15070 Obj

if True == tmp15082 {
tmp15071 := Call2(__e, SymFn(symshen_4lazyderef), V5252, V5253)


let__13442 := tmp15071
_ = let__13442

tmp15072 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15073 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15073

tmp15074 := Call2(__e, SymFn(symshen_4lazyderef), V5251, V5253)


tmp15075 := PrimGuard1(__e, symnumber_2, PrimIsNumber, tmp15074)

return TailCall5(__e, SymFn(symwhen), tmp15075, V5253, V5254, V5255, V5256)


panic("unreachable")
})

let__13443 := tmp15072
_ = let__13443

tmp15081 := GEq(__e, let__13442, symnumber)

var ifres15076 Obj

if True == tmp15081 {
tmp15077 := Call1(__e, SymFn(symthaw), let__13443)


ifres15076 = tmp15077


} else {
tmp15080 := Call1(__e, SymFn(symshen_4pvar_2), let__13442)


var ifres15078 Obj

if True == tmp15080 {
tmp15079 := Call4(__e, SymFn(symshen_4bind_b), let__13442, symnumber, V5253, let__13443)


ifres15078 = tmp15079


} else {
ifres15078 = False


}

ifres15076 = ifres15078


}

ifres15070 = ifres15076


} else {
ifres15070 = False


}

let__13441 := ifres15070
_ = let__13441

tmp15172 := GEq(__e, let__13441, False)

if True == tmp15172 {
tmp15095 := Call1(__e, SymFn(symshen_4unlocked_2), V5254)


var ifres15083 Obj

if True == tmp15095 {
tmp15084 := Call2(__e, SymFn(symshen_4lazyderef), V5252, V5253)


let__13445 := tmp15084
_ = let__13445

tmp15085 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15086 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15086

tmp15087 := Call2(__e, SymFn(symshen_4lazyderef), V5251, V5253)


tmp15088 := Call1(__e, SymFn(symboolean_2), tmp15087)


return TailCall5(__e, SymFn(symwhen), tmp15088, V5253, V5254, V5255, V5256)


panic("unreachable")
})

let__13446 := tmp15085
_ = let__13446

tmp15094 := GEq(__e, let__13445, symboolean)

var ifres15089 Obj

if True == tmp15094 {
tmp15090 := Call1(__e, SymFn(symthaw), let__13446)


ifres15089 = tmp15090


} else {
tmp15093 := Call1(__e, SymFn(symshen_4pvar_2), let__13445)


var ifres15091 Obj

if True == tmp15093 {
tmp15092 := Call4(__e, SymFn(symshen_4bind_b), let__13445, symboolean, V5253, let__13446)


ifres15091 = tmp15092


} else {
ifres15091 = False


}

ifres15089 = ifres15091


}

ifres15083 = ifres15089


} else {
ifres15083 = False


}

let__13444 := ifres15083
_ = let__13444

tmp15170 := GEq(__e, let__13444, False)

if True == tmp15170 {
tmp15108 := Call1(__e, SymFn(symshen_4unlocked_2), V5254)


var ifres15096 Obj

if True == tmp15108 {
tmp15097 := Call2(__e, SymFn(symshen_4lazyderef), V5252, V5253)


let__13448 := tmp15097
_ = let__13448

tmp15098 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15099 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15099

tmp15100 := Call2(__e, SymFn(symshen_4lazyderef), V5251, V5253)


tmp15101 := PrimGuard1(__e, symstring_2, PrimIsString, tmp15100)

return TailCall5(__e, SymFn(symwhen), tmp15101, V5253, V5254, V5255, V5256)


panic("unreachable")
})

let__13449 := tmp15098
_ = let__13449

tmp15107 := GEq(__e, let__13448, symstring)

var ifres15102 Obj

if True == tmp15107 {
tmp15103 := Call1(__e, SymFn(symthaw), let__13449)


ifres15102 = tmp15103


} else {
tmp15106 := Call1(__e, SymFn(symshen_4pvar_2), let__13448)


var ifres15104 Obj

if True == tmp15106 {
tmp15105 := Call4(__e, SymFn(symshen_4bind_b), let__13448, symstring, V5253, let__13449)


ifres15104 = tmp15105


} else {
ifres15104 = False


}

ifres15102 = ifres15104


}

ifres15096 = ifres15102


} else {
ifres15096 = False


}

let__13447 := ifres15096
_ = let__13447

tmp15168 := GEq(__e, let__13447, False)

if True == tmp15168 {
tmp15121 := Call1(__e, SymFn(symshen_4unlocked_2), V5254)


var ifres15109 Obj

if True == tmp15121 {
tmp15110 := Call2(__e, SymFn(symshen_4lazyderef), V5252, V5253)


let__13451 := tmp15110
_ = let__13451

tmp15111 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15112 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15112

tmp15113 := Call2(__e, SymFn(symshen_4lazyderef), V5251, V5253)


tmp15114 := PrimGuard1(__e, symsymbol_2, PrimIsSymbol, tmp15113)

return TailCall5(__e, SymFn(symwhen), tmp15114, V5253, V5254, V5255, V5256)


panic("unreachable")
})

let__13452 := tmp15111
_ = let__13452

tmp15120 := GEq(__e, let__13451, symsymbol)

var ifres15115 Obj

if True == tmp15120 {
tmp15116 := Call1(__e, SymFn(symthaw), let__13452)


ifres15115 = tmp15116


} else {
tmp15119 := Call1(__e, SymFn(symshen_4pvar_2), let__13451)


var ifres15117 Obj

if True == tmp15119 {
tmp15118 := Call4(__e, SymFn(symshen_4bind_b), let__13451, symsymbol, V5253, let__13452)


ifres15117 = tmp15118


} else {
ifres15117 = False


}

ifres15115 = ifres15117


}

ifres15109 = ifres15115


} else {
ifres15109 = False


}

let__13450 := ifres15109
_ = let__13450

tmp15166 := GEq(__e, let__13450, False)

if True == tmp15166 {
tmp15164 := Call1(__e, SymFn(symshen_4unlocked_2), V5254)


if True == tmp15164 {
tmp15122 := Call2(__e, SymFn(symshen_4lazyderef), V5251, V5253)


let__13453 := tmp15122
_ = let__13453

tmp15162 := GEq(__e, let__13453, Nil)

if True == tmp15162 {
tmp15123 := Call2(__e, SymFn(symshen_4lazyderef), V5252, V5253)


let__13454 := tmp15123
_ = let__13454

tmp15124 := MakeNative1(func(__e *ControlFlow, Z5272 Obj) Obj {
tmp15125 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15125

return TailCall1(__e, SymFn(symthaw), V5256)


panic("unreachable")
})

let__13455 := tmp15124
_ = let__13455

tmp15160 := GConsP(__e, let__13454)

if True == tmp15160 {
tmp15126 := GHd(__e, let__13454)

tmp15127 := Call2(__e, SymFn(symshen_4lazyderef), tmp15126, V5253)


let__13456 := tmp15127
_ = let__13456

tmp15128 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15129 := GTl(__e, let__13454)

tmp15130 := Call2(__e, SymFn(symshen_4lazyderef), tmp15129, V5253)


let__13458 := tmp15130
_ = let__13458

tmp15131 := MakeNative1(func(__e *ControlFlow, Z5277 Obj) Obj {
return TailCall1(__e, let__13455, Z5277)
panic("unreachable")
})

let__13459 := tmp15131
_ = let__13459

tmp15147 := GConsP(__e, let__13458)

if True == tmp15147 {
tmp15132 := GHd(__e, let__13458)

let__13460 := tmp15132
_ = let__13460

tmp15133 := GTl(__e, let__13458)

tmp15134 := Call2(__e, SymFn(symshen_4lazyderef), tmp15133, V5253)


let__13461 := tmp15134
_ = let__13461

tmp15135 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13459, let__13460)
panic("unreachable")
})

let__13462 := tmp15135
_ = let__13462

tmp15139 := GEq(__e, let__13461, Nil)

if True == tmp15139 {
return TailCall1(__e, SymFn(symthaw), let__13462)
} else {
tmp15137 := Call1(__e, SymFn(symshen_4pvar_2), let__13461)


if True == tmp15137 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__13461, Nil, V5253, let__13462)
} else {
return False
}


}


} else {
tmp15145 := Call1(__e, SymFn(symshen_4pvar_2), let__13458)


if True == tmp15145 {
tmp15140 := Call1(__e, SymFn(symshen_4newpv), V5253)


let__13463 := tmp15140
_ = let__13463

tmp15141 := GCons(__e, let__13463, Nil)

tmp15142 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13459, let__13463)
panic("unreachable")
})

tmp15143 := Call4(__e, SymFn(symshen_4bind_b), let__13458, tmp15141, V5253, tmp15142)


return TailCall2(__e, SymFn(symshen_4gc), V5253, tmp15143)


} else {
return False
}


}


panic("unreachable")
})

let__13457 := tmp15128
_ = let__13457

tmp15151 := GEq(__e, let__13456, symlist)

if True == tmp15151 {
return TailCall1(__e, SymFn(symthaw), let__13457)
} else {
tmp15149 := Call1(__e, SymFn(symshen_4pvar_2), let__13456)


if True == tmp15149 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__13456, symlist, V5253, let__13457)
} else {
return False
}


}


} else {
tmp15158 := Call1(__e, SymFn(symshen_4pvar_2), let__13454)


if True == tmp15158 {
tmp15152 := Call1(__e, SymFn(symshen_4newpv), V5253)


let__13464 := tmp15152
_ = let__13464

tmp15153 := GCons(__e, let__13464, Nil)

tmp15154 := GCons(__e, symlist, tmp15153)

tmp15155 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13455, let__13464)
panic("unreachable")
})

tmp15156 := Call4(__e, SymFn(symshen_4bind_b), let__13454, tmp15154, V5253, tmp15155)


return TailCall2(__e, SymFn(symshen_4gc), V5253, tmp15156)


} else {
return False
}


}


} else {
return False
}


} else {
return False
}


} else {
return let__13450
}


} else {
return let__13447
}


} else {
return let__13444
}


} else {
return let__13441
}


panic("unreachable")
})

tmp15173 := Call2(__e, ns2_1set, symshen_4primitive, tmp15069)


_ = tmp15173

tmp15174 := MakeNative(func(__e *ControlFlow) {
V5283 := __e.Get(1)
V5284 := __e.Get(2)
V5285 := __e.Get(3)
V5286 := __e.Get(4)
V5287 := __e.Get(5)
V5288 := __e.Get(6)
V5289 := __e.Get(7)
__e.ReturnDirect(func() Obj {
tmp15177 := Call2(__e, SymFn(symshen_4lazyderef), V5285, V5286)


tmp15178 := GEq(__e, tmp15177, Nil)

if True == tmp15178 {
return False
} else {
tmp15175 := Call2(__e, SymFn(symshen_4deref), V5283, V5286)


__e.TailApply(SymFn(symshen_4by_1hypothesis_1h), tmp15175, V5284, V5285, V5286, V5287, V5288, V5289)
return nil


}


panic("unreachable")
}())
}, 7)

tmp15179 := Call2(__e, ns2_1set, symshen_4by_1hypothesis, tmp15174)


_ = tmp15179

tmp15180 := MakeNative(func(__e *ControlFlow) {
__self := __e.Get(0)
__self1 := __e.Get(1)
__self2 := __e.Get(2)
__self3 := __e.Get(3)
__self4 := __e.Get(4)
__self5 := __e.Get(5)
__self6 := __e.Get(6)
__self7 := __e.Get(7)
__e.ReturnDirect(func() Obj {
__selftop:
V5290 := __self1
_ = V5290
V5291 := __self2
_ = V5291
V5292 := __self3
_ = V5292
V5293 := __self4
_ = V5293
V5294 := __self5
_ = V5294
V5295 := __self6
_ = V5295
V5296 := __self7
_ = V5296
tmp15213 := Call1(__e, SymFn(symshen_4unlocked_2), V5294)


var ifres15181 Obj

if True == tmp15213 {
tmp15182 := Call2(__e, SymFn(symshen_4lazyderef), V5292, V5293)


let__13466 := tmp15182
_ = let__13466

tmp15212 := GConsP(__e, let__13466)

var ifres15183 Obj

if True == tmp15212 {
tmp15184 := GHd(__e, let__13466)

tmp15185 := Call2(__e, SymFn(symshen_4lazyderef), tmp15184, V5293)


let__13467 := tmp15185
_ = let__13467

tmp15211 := GConsP(__e, let__13467)

var ifres15186 Obj

if True == tmp15211 {
tmp15187 := GHd(__e, let__13467)

let__13468 := tmp15187
_ = let__13468

tmp15188 := GTl(__e, let__13467)

tmp15189 := Call2(__e, SymFn(symshen_4lazyderef), tmp15188, V5293)


let__13469 := tmp15189
_ = let__13469

tmp15210 := GConsP(__e, let__13469)

var ifres15190 Obj

if True == tmp15210 {
tmp15191 := GHd(__e, let__13469)

let__13470 := tmp15191
_ = let__13470

tmp15192 := GTl(__e, let__13469)

tmp15193 := Call2(__e, SymFn(symshen_4lazyderef), tmp15192, V5293)


let__13471 := tmp15193
_ = let__13471

tmp15209 := GConsP(__e, let__13471)

var ifres15194 Obj

if True == tmp15209 {
tmp15195 := GHd(__e, let__13471)

let__13472 := tmp15195
_ = let__13472

tmp15196 := GTl(__e, let__13471)

tmp15197 := Call2(__e, SymFn(symshen_4lazyderef), tmp15196, V5293)


let__13473 := tmp15197
_ = let__13473

tmp15208 := GEq(__e, let__13473, Nil)

var ifres15198 Obj

if True == tmp15208 {
tmp15199 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15199

tmp15200 := Call2(__e, SymFn(symshen_4deref), let__13470, V5293)


tmp15201 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp15202 := GEq(__e, tmp15200, tmp15201)

tmp15203 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15204 := Call2(__e, SymFn(symshen_4deref), let__13468, V5293)


tmp15205 := GEq(__e, V5290, tmp15204)

tmp15206 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall6(__e, SymFn(symis_b), V5291, let__13472, V5293, V5294, V5295, V5296)
panic("unreachable")
})

return TailCall5(__e, SymFn(symwhen), tmp15205, V5293, V5294, V5295, tmp15206)


panic("unreachable")
})

tmp15207 := Call5(__e, SymFn(symwhen), tmp15202, V5293, V5294, V5295, tmp15203)


ifres15198 = tmp15207


} else {
ifres15198 = False


}

ifres15194 = ifres15198


} else {
ifres15194 = False


}

ifres15190 = ifres15194


} else {
ifres15190 = False


}

ifres15186 = ifres15190


} else {
ifres15186 = False


}

ifres15183 = ifres15186


} else {
ifres15183 = False


}

ifres15181 = ifres15183


} else {
ifres15181 = False


}

let__13465 := ifres15181
_ = let__13465

tmp15222 := GEq(__e, let__13465, False)

if True == tmp15222 {
tmp15220 := Call1(__e, SymFn(symshen_4unlocked_2), V5294)


if True == tmp15220 {
tmp15214 := Call2(__e, SymFn(symshen_4lazyderef), V5292, V5293)


let__13474 := tmp15214
_ = let__13474

tmp15218 := GConsP(__e, let__13474)

if True == tmp15218 {
tmp15215 := GTl(__e, let__13474)

let__13475 := tmp15215
_ = let__13475

tmp15216 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15216

if SymFn(symshen_4by_1hypothesis_1h) == __self {
__self1, __self2, __self3, __self4, __self5, __self6, __self7 = V5290, V5291, let__13475, V5293, V5294, V5295, V5296
__e.Tick()
goto __selftop
}
__e.TailApply(SymFn(symshen_4by_1hypothesis_1h), V5290, V5291, let__13475, V5293, V5294, V5295, V5296)
return nil


} else {
return False
}


} else {
return False
}


} else {
return let__13465
}


panic("unreachable")
}())
}, 7)

tmp15223 := Call2(__e, ns2_1set, symshen_4by_1hypothesis_1h, tmp15180)


_ = tmp15223

tmp15224 := MakeNative6(func(__e *ControlFlow, V5308, V5309, V5310, V5311, V5312, V5313 Obj) Obj {
tmp15229 := Call1(__e, SymFn(symshen_4unlocked_2), V5311)


if True == tmp15229 {
tmp15225 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15225

tmp15226 := GValue(__e, symshen_4_dsigf_d)

tmp15227 := Call2(__e, SymFn(symassoc), V5308, tmp15226)


return TailCall6(__e, SymFn(symshen_4sigf), tmp15227, V5309, V5310, V5311, V5312, V5313)


} else {
return False
}


panic("unreachable")
})

tmp15230 := Call2(__e, ns2_1set, symshen_4lookupsig, tmp15224)


_ = tmp15230

tmp15231 := MakeNative6(func(__e *ControlFlow, V5328, V5329, V5330, V5331, V5332, V5333 Obj) Obj {
tmp15238 := GConsP(__e, V5328)

if True == tmp15238 {
tmp15232 := GTl(__e, V5328)

tmp15233 := Call1(__e, tmp15232, V5329)


tmp15234 := Call1(__e, tmp15233, V5330)


tmp15235 := Call1(__e, tmp15234, V5331)


tmp15236 := Call1(__e, tmp15235, V5332)


return TailCall1(__e, tmp15236, V5333)


} else {
return False
}


panic("unreachable")
})

tmp15239 := Call2(__e, ns2_1set, symshen_4sigf, tmp15231)


_ = tmp15239

tmp15240 := MakeNative1(func(__e *ControlFlow, V5334 Obj) Obj {
tmp15241 := PrimGuard1(__e, symabsvector, PrimAbsvector, MakeInteger(3))

let__13476 := tmp15241
_ = let__13476

tmp15242 := GVecSet(__e, let__13476, MakeInteger(0), symshen_4print_1freshterm)

let__13477 := tmp15242
_ = let__13477

tmp15243 := GVecSet(__e, let__13477, MakeInteger(1), V5334)

let__13478 := tmp15243
_ = let__13478

tmp15244 := GValue(__e, symshen_4_dgensym_d)

tmp15246 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symset) {
return PrimSet(symshen_4_dgensym_d, GAdd(__e, MakeInteger(1), tmp15244))
}
__typedArg0 := symshen_4_dgensym_d
__typedArg1 := GAdd(__e, MakeInteger(1), tmp15244)
return Call2(__e, SymFn(symset), __typedArg0, __typedArg1)
})()

tmp15247 := GVecSet(__e, let__13478, MakeInteger(2), tmp15246)

let__13479 := tmp15247
_ = let__13479

return let__13479


panic("unreachable")
})

tmp15248 := Call2(__e, ns2_1set, symshen_4freshterm, tmp15240)


_ = tmp15248

tmp15249 := MakeNative1(func(__e *ControlFlow, V5339 Obj) Obj {
tmp15250 := GVecGet(__e, V5339, MakeInteger(1))

tmp15251 := Call3(__e, SymFn(symshen_4app), tmp15250, MakeString(""), symshen_4a)


return PrimGuard2(__e, symcn, PrimStringConcat, MakeString("&&"), tmp15251)


panic("unreachable")
})

tmp15252 := Call2(__e, ns2_1set, symshen_4print_1freshterm, tmp15249)


_ = tmp15252

tmp15253 := MakeNative(func(__e *ControlFlow) {
V5340 := __e.Get(1)
V5341 := __e.Get(2)
V5342 := __e.Get(3)
V5343 := __e.Get(4)
V5344 := __e.Get(5)
V5345 := __e.Get(6)
V5346 := __e.Get(7)
__e.ReturnDirect(func() Obj {
tmp15257 := Call2(__e, SymFn(symshen_4lazyderef), V5342, V5343)


tmp15258 := GEq(__e, tmp15257, Nil)

if True == tmp15258 {
return False
} else {
tmp15254 := Call2(__e, SymFn(symshen_4deref), V5340, V5343)


tmp15255 := Call2(__e, SymFn(symshen_4deref), V5341, V5343)


__e.TailApply(SymFn(symshen_4search_1user_1datatypes_1h), tmp15254, tmp15255, V5342, V5343, V5344, V5345, V5346)
return nil


}


panic("unreachable")
}())
}, 7)

tmp15259 := Call2(__e, ns2_1set, symshen_4search_1user_1datatypes, tmp15253)


_ = tmp15259

tmp15260 := MakeNative(func(__e *ControlFlow) {
__self := __e.Get(0)
__self1 := __e.Get(1)
__self2 := __e.Get(2)
__self3 := __e.Get(3)
__self4 := __e.Get(4)
__self5 := __e.Get(5)
__self6 := __e.Get(6)
__self7 := __e.Get(7)
__e.ReturnDirect(func() Obj {
__selftop:
V5347 := __self1
_ = V5347
V5348 := __self2
_ = V5348
V5349 := __self3
_ = V5349
V5350 := __self4
_ = V5350
V5351 := __self5
_ = V5351
V5352 := __self6
_ = V5352
V5353 := __self7
_ = V5353
tmp15275 := Call1(__e, SymFn(symshen_4unlocked_2), V5351)


var ifres15261 Obj

if True == tmp15275 {
tmp15262 := Call2(__e, SymFn(symshen_4lazyderef), V5349, V5350)


let__13481 := tmp15262
_ = let__13481

tmp15274 := GConsP(__e, let__13481)

var ifres15263 Obj

if True == tmp15274 {
tmp15264 := GHd(__e, let__13481)

tmp15265 := Call2(__e, SymFn(symshen_4lazyderef), tmp15264, V5350)


let__13482 := tmp15265
_ = let__13482

tmp15273 := GConsP(__e, let__13482)

var ifres15266 Obj

if True == tmp15273 {
tmp15267 := GTl(__e, let__13482)

let__13483 := tmp15267
_ = let__13483

tmp15268 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15268

tmp15269 := Call2(__e, SymFn(symshen_4deref), let__13483, V5350)


tmp15270 := Call1(__e, tmp15269, V5347)


tmp15271 := Call1(__e, tmp15270, V5348)


tmp15272 := Call5(__e, SymFn(symcall), tmp15271, V5350, V5351, V5352, V5353)


ifres15266 = tmp15272


} else {
ifres15266 = False


}

ifres15263 = ifres15266


} else {
ifres15263 = False


}

ifres15261 = ifres15263


} else {
ifres15261 = False


}

let__13480 := ifres15261
_ = let__13480

tmp15284 := GEq(__e, let__13480, False)

if True == tmp15284 {
tmp15282 := Call1(__e, SymFn(symshen_4unlocked_2), V5351)


if True == tmp15282 {
tmp15276 := Call2(__e, SymFn(symshen_4lazyderef), V5349, V5350)


let__13484 := tmp15276
_ = let__13484

tmp15280 := GConsP(__e, let__13484)

if True == tmp15280 {
tmp15277 := GTl(__e, let__13484)

let__13485 := tmp15277
_ = let__13485

tmp15278 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15278

if SymFn(symshen_4search_1user_1datatypes_1h) == __self {
__self1, __self2, __self3, __self4, __self5, __self6, __self7 = V5347, V5348, let__13485, V5350, V5351, V5352, V5353
__e.Tick()
goto __selftop
}
__e.TailApply(SymFn(symshen_4search_1user_1datatypes_1h), V5347, V5348, let__13485, V5350, V5351, V5352, V5353)
return nil


} else {
return False
}


} else {
return False
}


} else {
return let__13480
}


panic("unreachable")
}())
}, 7)

tmp15285 := Call2(__e, ns2_1set, symshen_4search_1user_1datatypes_1h, tmp15260)


_ = tmp15285

tmp15286 := MakeNative(func(__e *ControlFlow) {
V5360 := __e.Get(1)
V5361 := __e.Get(2)
V5362 := __e.Get(3)
V5363 := __e.Get(4)
V5364 := __e.Get(5)
V5365 := __e.Get(6)
V5366 := __e.Get(7)
__e.ReturnDirect(func() Obj {
let__13486 := GAdd(__e, V5365, MakeInteger(1))
_ = let__13486

tmp15298 := Call1(__e, SymFn(symshen_4unlocked_2), V5364)


var ifres15288 Obj

if True == tmp15298 {
tmp15289 := Call2(__e, SymFn(symshen_4lazyderef), V5360, V5363)


let__13488 := tmp15289
_ = let__13488

tmp15297 := GEq(__e, let__13488, Nil)

var ifres15290 Obj

if True == tmp15297 {
tmp15291 := Call2(__e, SymFn(symshen_4lazyderef), V5362, V5363)


let__13489 := tmp15291
_ = let__13489

tmp15296 := GEq(__e, let__13489, True)

var ifres15292 Obj

if True == tmp15296 {
tmp15293 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15293

tmp15294 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall6(__e, SymFn(symbind), V5361, Nil, V5363, V5364, let__13486, V5366)
panic("unreachable")
})

tmp15295 := Call4(__e, SymFn(symshen_4cut), V5363, V5364, let__13486, tmp15294)


ifres15292 = tmp15295


} else {
ifres15292 = False


}

ifres15290 = ifres15292


} else {
ifres15290 = False


}

ifres15288 = ifres15290


} else {
ifres15288 = False


}

let__13487 := ifres15288
_ = let__13487

tmp15641 := GEq(__e, let__13487, False)

if True == tmp15641 {
tmp15377 := Call1(__e, SymFn(symshen_4unlocked_2), V5364)


var ifres15299 Obj

if True == tmp15377 {
tmp15300 := Call2(__e, SymFn(symshen_4lazyderef), V5360, V5363)


let__13491 := tmp15300
_ = let__13491

tmp15376 := GConsP(__e, let__13491)

var ifres15301 Obj

if True == tmp15376 {
tmp15302 := GHd(__e, let__13491)

tmp15303 := Call2(__e, SymFn(symshen_4lazyderef), tmp15302, V5363)


let__13492 := tmp15303
_ = let__13492

tmp15375 := GConsP(__e, let__13492)

var ifres15304 Obj

if True == tmp15375 {
tmp15305 := GHd(__e, let__13492)

tmp15306 := Call2(__e, SymFn(symshen_4lazyderef), tmp15305, V5363)


let__13493 := tmp15306
_ = let__13493

tmp15374 := GConsP(__e, let__13493)

var ifres15307 Obj

if True == tmp15374 {
tmp15308 := GHd(__e, let__13493)

tmp15309 := Call2(__e, SymFn(symshen_4lazyderef), tmp15308, V5363)


let__13494 := tmp15309
_ = let__13494

tmp15373 := GEq(__e, let__13494, symcons)

var ifres15310 Obj

if True == tmp15373 {
tmp15311 := GTl(__e, let__13493)

tmp15312 := Call2(__e, SymFn(symshen_4lazyderef), tmp15311, V5363)


let__13495 := tmp15312
_ = let__13495

tmp15372 := GConsP(__e, let__13495)

var ifres15313 Obj

if True == tmp15372 {
tmp15314 := GHd(__e, let__13495)

let__13496 := tmp15314
_ = let__13496

tmp15315 := GTl(__e, let__13495)

tmp15316 := Call2(__e, SymFn(symshen_4lazyderef), tmp15315, V5363)


let__13497 := tmp15316
_ = let__13497

tmp15371 := GConsP(__e, let__13497)

var ifres15317 Obj

if True == tmp15371 {
tmp15318 := GHd(__e, let__13497)

let__13498 := tmp15318
_ = let__13498

tmp15319 := GTl(__e, let__13497)

tmp15320 := Call2(__e, SymFn(symshen_4lazyderef), tmp15319, V5363)


let__13499 := tmp15320
_ = let__13499

tmp15370 := GEq(__e, let__13499, Nil)

var ifres15321 Obj

if True == tmp15370 {
tmp15322 := GTl(__e, let__13492)

tmp15323 := Call2(__e, SymFn(symshen_4lazyderef), tmp15322, V5363)


let__13500 := tmp15323
_ = let__13500

tmp15369 := GConsP(__e, let__13500)

var ifres15324 Obj

if True == tmp15369 {
tmp15325 := GHd(__e, let__13500)

let__13501 := tmp15325
_ = let__13501

tmp15326 := GTl(__e, let__13500)

tmp15327 := Call2(__e, SymFn(symshen_4lazyderef), tmp15326, V5363)


let__13502 := tmp15327
_ = let__13502

tmp15368 := GConsP(__e, let__13502)

var ifres15328 Obj

if True == tmp15368 {
tmp15329 := GHd(__e, let__13502)

tmp15330 := Call2(__e, SymFn(symshen_4lazyderef), tmp15329, V5363)


let__13503 := tmp15330
_ = let__13503

tmp15367 := GConsP(__e, let__13503)

var ifres15331 Obj

if True == tmp15367 {
tmp15332 := GHd(__e, let__13503)

tmp15333 := Call2(__e, SymFn(symshen_4lazyderef), tmp15332, V5363)


let__13504 := tmp15333
_ = let__13504

tmp15366 := GEq(__e, let__13504, symlist)

var ifres15334 Obj

if True == tmp15366 {
tmp15335 := GTl(__e, let__13503)

tmp15336 := Call2(__e, SymFn(symshen_4lazyderef), tmp15335, V5363)


let__13505 := tmp15336
_ = let__13505

tmp15365 := GConsP(__e, let__13505)

var ifres15337 Obj

if True == tmp15365 {
tmp15338 := GHd(__e, let__13505)

let__13506 := tmp15338
_ = let__13506

tmp15339 := GTl(__e, let__13505)

tmp15340 := Call2(__e, SymFn(symshen_4lazyderef), tmp15339, V5363)


let__13507 := tmp15340
_ = let__13507

tmp15364 := GEq(__e, let__13507, Nil)

var ifres15341 Obj

if True == tmp15364 {
tmp15342 := GTl(__e, let__13502)

tmp15343 := Call2(__e, SymFn(symshen_4lazyderef), tmp15342, V5363)


let__13508 := tmp15343
_ = let__13508

tmp15363 := GEq(__e, let__13508, Nil)

var ifres15344 Obj

if True == tmp15363 {
tmp15345 := GTl(__e, let__13491)

let__13509 := tmp15345
_ = let__13509

tmp15346 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15346

tmp15347 := Call2(__e, SymFn(symshen_4deref), let__13501, V5363)


tmp15348 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp15349 := GEq(__e, tmp15347, tmp15348)

tmp15350 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15351 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15352 := GCons(__e, let__13506, Nil)

tmp15353 := GCons(__e, let__13501, tmp15352)

tmp15354 := GCons(__e, let__13496, tmp15353)

tmp15355 := GCons(__e, let__13506, Nil)

tmp15356 := GCons(__e, symlist, tmp15355)

tmp15357 := GCons(__e, tmp15356, Nil)

tmp15358 := GCons(__e, let__13501, tmp15357)

tmp15359 := GCons(__e, let__13498, tmp15358)

tmp15360 := GCons(__e, tmp15359, let__13509)

tmp15361 := GCons(__e, tmp15354, tmp15360)

__e.TailApply(SymFn(symshen_4l_1rules), tmp15361, V5361, True, V5363, V5364, let__13486, V5366)
return nil


panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V5363, V5364, let__13486, tmp15351)


panic("unreachable")
})

tmp15362 := Call5(__e, SymFn(symwhen), tmp15349, V5363, V5364, let__13486, tmp15350)


ifres15344 = tmp15362


} else {
ifres15344 = False


}

ifres15341 = ifres15344


} else {
ifres15341 = False


}

ifres15337 = ifres15341


} else {
ifres15337 = False


}

ifres15334 = ifres15337


} else {
ifres15334 = False


}

ifres15331 = ifres15334


} else {
ifres15331 = False


}

ifres15328 = ifres15331


} else {
ifres15328 = False


}

ifres15324 = ifres15328


} else {
ifres15324 = False


}

ifres15321 = ifres15324


} else {
ifres15321 = False


}

ifres15317 = ifres15321


} else {
ifres15317 = False


}

ifres15313 = ifres15317


} else {
ifres15313 = False


}

ifres15310 = ifres15313


} else {
ifres15310 = False


}

ifres15307 = ifres15310


} else {
ifres15307 = False


}

ifres15304 = ifres15307


} else {
ifres15304 = False


}

ifres15301 = ifres15304


} else {
ifres15301 = False


}

ifres15299 = ifres15301


} else {
ifres15299 = False


}

let__13490 := ifres15299
_ = let__13490

tmp15639 := GEq(__e, let__13490, False)

if True == tmp15639 {
tmp15459 := Call1(__e, SymFn(symshen_4unlocked_2), V5364)


var ifres15378 Obj

if True == tmp15459 {
tmp15379 := Call2(__e, SymFn(symshen_4lazyderef), V5360, V5363)


let__13511 := tmp15379
_ = let__13511

tmp15458 := GConsP(__e, let__13511)

var ifres15380 Obj

if True == tmp15458 {
tmp15381 := GHd(__e, let__13511)

tmp15382 := Call2(__e, SymFn(symshen_4lazyderef), tmp15381, V5363)


let__13512 := tmp15382
_ = let__13512

tmp15457 := GConsP(__e, let__13512)

var ifres15383 Obj

if True == tmp15457 {
tmp15384 := GHd(__e, let__13512)

tmp15385 := Call2(__e, SymFn(symshen_4lazyderef), tmp15384, V5363)


let__13513 := tmp15385
_ = let__13513

tmp15456 := GConsP(__e, let__13513)

var ifres15386 Obj

if True == tmp15456 {
tmp15387 := GHd(__e, let__13513)

tmp15388 := Call2(__e, SymFn(symshen_4lazyderef), tmp15387, V5363)


let__13514 := tmp15388
_ = let__13514

tmp15455 := GEq(__e, let__13514, sym_8p)

var ifres15389 Obj

if True == tmp15455 {
tmp15390 := GTl(__e, let__13513)

tmp15391 := Call2(__e, SymFn(symshen_4lazyderef), tmp15390, V5363)


let__13515 := tmp15391
_ = let__13515

tmp15454 := GConsP(__e, let__13515)

var ifres15392 Obj

if True == tmp15454 {
tmp15393 := GHd(__e, let__13515)

let__13516 := tmp15393
_ = let__13516

tmp15394 := GTl(__e, let__13515)

tmp15395 := Call2(__e, SymFn(symshen_4lazyderef), tmp15394, V5363)


let__13517 := tmp15395
_ = let__13517

tmp15453 := GConsP(__e, let__13517)

var ifres15396 Obj

if True == tmp15453 {
tmp15397 := GHd(__e, let__13517)

let__13518 := tmp15397
_ = let__13518

tmp15398 := GTl(__e, let__13517)

tmp15399 := Call2(__e, SymFn(symshen_4lazyderef), tmp15398, V5363)


let__13519 := tmp15399
_ = let__13519

tmp15452 := GEq(__e, let__13519, Nil)

var ifres15400 Obj

if True == tmp15452 {
tmp15401 := GTl(__e, let__13512)

tmp15402 := Call2(__e, SymFn(symshen_4lazyderef), tmp15401, V5363)


let__13520 := tmp15402
_ = let__13520

tmp15451 := GConsP(__e, let__13520)

var ifres15403 Obj

if True == tmp15451 {
tmp15404 := GHd(__e, let__13520)

let__13521 := tmp15404
_ = let__13521

tmp15405 := GTl(__e, let__13520)

tmp15406 := Call2(__e, SymFn(symshen_4lazyderef), tmp15405, V5363)


let__13522 := tmp15406
_ = let__13522

tmp15450 := GConsP(__e, let__13522)

var ifres15407 Obj

if True == tmp15450 {
tmp15408 := GHd(__e, let__13522)

tmp15409 := Call2(__e, SymFn(symshen_4lazyderef), tmp15408, V5363)


let__13523 := tmp15409
_ = let__13523

tmp15449 := GConsP(__e, let__13523)

var ifres15410 Obj

if True == tmp15449 {
tmp15411 := GHd(__e, let__13523)

let__13524 := tmp15411
_ = let__13524

tmp15412 := GTl(__e, let__13523)

tmp15413 := Call2(__e, SymFn(symshen_4lazyderef), tmp15412, V5363)


let__13525 := tmp15413
_ = let__13525

tmp15448 := GConsP(__e, let__13525)

var ifres15414 Obj

if True == tmp15448 {
tmp15415 := GHd(__e, let__13525)

tmp15416 := Call2(__e, SymFn(symshen_4lazyderef), tmp15415, V5363)


let__13526 := tmp15416
_ = let__13526

tmp15447 := GEq(__e, let__13526, sym_d)

var ifres15417 Obj

if True == tmp15447 {
tmp15418 := GTl(__e, let__13525)

tmp15419 := Call2(__e, SymFn(symshen_4lazyderef), tmp15418, V5363)


let__13527 := tmp15419
_ = let__13527

tmp15446 := GConsP(__e, let__13527)

var ifres15420 Obj

if True == tmp15446 {
tmp15421 := GHd(__e, let__13527)

let__13528 := tmp15421
_ = let__13528

tmp15422 := GTl(__e, let__13527)

tmp15423 := Call2(__e, SymFn(symshen_4lazyderef), tmp15422, V5363)


let__13529 := tmp15423
_ = let__13529

tmp15445 := GEq(__e, let__13529, Nil)

var ifres15424 Obj

if True == tmp15445 {
tmp15425 := GTl(__e, let__13522)

tmp15426 := Call2(__e, SymFn(symshen_4lazyderef), tmp15425, V5363)


let__13530 := tmp15426
_ = let__13530

tmp15444 := GEq(__e, let__13530, Nil)

var ifres15427 Obj

if True == tmp15444 {
tmp15428 := GTl(__e, let__13511)

let__13531 := tmp15428
_ = let__13531

tmp15429 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15429

tmp15430 := Call2(__e, SymFn(symshen_4deref), let__13521, V5363)


tmp15431 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp15432 := GEq(__e, tmp15430, tmp15431)

tmp15433 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15434 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15435 := GCons(__e, let__13524, Nil)

tmp15436 := GCons(__e, let__13521, tmp15435)

tmp15437 := GCons(__e, let__13516, tmp15436)

tmp15438 := GCons(__e, let__13528, Nil)

tmp15439 := GCons(__e, let__13521, tmp15438)

tmp15440 := GCons(__e, let__13518, tmp15439)

tmp15441 := GCons(__e, tmp15440, let__13531)

tmp15442 := GCons(__e, tmp15437, tmp15441)

__e.TailApply(SymFn(symshen_4l_1rules), tmp15442, V5361, True, V5363, V5364, let__13486, V5366)
return nil


panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V5363, V5364, let__13486, tmp15434)


panic("unreachable")
})

tmp15443 := Call5(__e, SymFn(symwhen), tmp15432, V5363, V5364, let__13486, tmp15433)


ifres15427 = tmp15443


} else {
ifres15427 = False


}

ifres15424 = ifres15427


} else {
ifres15424 = False


}

ifres15420 = ifres15424


} else {
ifres15420 = False


}

ifres15417 = ifres15420


} else {
ifres15417 = False


}

ifres15414 = ifres15417


} else {
ifres15414 = False


}

ifres15410 = ifres15414


} else {
ifres15410 = False


}

ifres15407 = ifres15410


} else {
ifres15407 = False


}

ifres15403 = ifres15407


} else {
ifres15403 = False


}

ifres15400 = ifres15403


} else {
ifres15400 = False


}

ifres15396 = ifres15400


} else {
ifres15396 = False


}

ifres15392 = ifres15396


} else {
ifres15392 = False


}

ifres15389 = ifres15392


} else {
ifres15389 = False


}

ifres15386 = ifres15389


} else {
ifres15386 = False


}

ifres15383 = ifres15386


} else {
ifres15383 = False


}

ifres15380 = ifres15383


} else {
ifres15380 = False


}

ifres15378 = ifres15380


} else {
ifres15378 = False


}

let__13510 := ifres15378
_ = let__13510

tmp15637 := GEq(__e, let__13510, False)

if True == tmp15637 {
tmp15523 := Call1(__e, SymFn(symshen_4unlocked_2), V5364)


var ifres15460 Obj

if True == tmp15523 {
tmp15461 := Call2(__e, SymFn(symshen_4lazyderef), V5360, V5363)


let__13533 := tmp15461
_ = let__13533

tmp15522 := GConsP(__e, let__13533)

var ifres15462 Obj

if True == tmp15522 {
tmp15463 := GHd(__e, let__13533)

tmp15464 := Call2(__e, SymFn(symshen_4lazyderef), tmp15463, V5363)


let__13534 := tmp15464
_ = let__13534

tmp15521 := GConsP(__e, let__13534)

var ifres15465 Obj

if True == tmp15521 {
tmp15466 := GHd(__e, let__13534)

tmp15467 := Call2(__e, SymFn(symshen_4lazyderef), tmp15466, V5363)


let__13535 := tmp15467
_ = let__13535

tmp15520 := GConsP(__e, let__13535)

var ifres15468 Obj

if True == tmp15520 {
tmp15469 := GHd(__e, let__13535)

tmp15470 := Call2(__e, SymFn(symshen_4lazyderef), tmp15469, V5363)


let__13536 := tmp15470
_ = let__13536

tmp15519 := GEq(__e, let__13536, sym_8s)

var ifres15471 Obj

if True == tmp15519 {
tmp15472 := GTl(__e, let__13535)

tmp15473 := Call2(__e, SymFn(symshen_4lazyderef), tmp15472, V5363)


let__13537 := tmp15473
_ = let__13537

tmp15518 := GConsP(__e, let__13537)

var ifres15474 Obj

if True == tmp15518 {
tmp15475 := GHd(__e, let__13537)

let__13538 := tmp15475
_ = let__13538

tmp15476 := GTl(__e, let__13537)

tmp15477 := Call2(__e, SymFn(symshen_4lazyderef), tmp15476, V5363)


let__13539 := tmp15477
_ = let__13539

tmp15517 := GConsP(__e, let__13539)

var ifres15478 Obj

if True == tmp15517 {
tmp15479 := GHd(__e, let__13539)

let__13540 := tmp15479
_ = let__13540

tmp15480 := GTl(__e, let__13539)

tmp15481 := Call2(__e, SymFn(symshen_4lazyderef), tmp15480, V5363)


let__13541 := tmp15481
_ = let__13541

tmp15516 := GEq(__e, let__13541, Nil)

var ifres15482 Obj

if True == tmp15516 {
tmp15483 := GTl(__e, let__13534)

tmp15484 := Call2(__e, SymFn(symshen_4lazyderef), tmp15483, V5363)


let__13542 := tmp15484
_ = let__13542

tmp15515 := GConsP(__e, let__13542)

var ifres15485 Obj

if True == tmp15515 {
tmp15486 := GHd(__e, let__13542)

let__13543 := tmp15486
_ = let__13543

tmp15487 := GTl(__e, let__13542)

tmp15488 := Call2(__e, SymFn(symshen_4lazyderef), tmp15487, V5363)


let__13544 := tmp15488
_ = let__13544

tmp15514 := GConsP(__e, let__13544)

var ifres15489 Obj

if True == tmp15514 {
tmp15490 := GHd(__e, let__13544)

tmp15491 := Call2(__e, SymFn(symshen_4lazyderef), tmp15490, V5363)


let__13545 := tmp15491
_ = let__13545

tmp15513 := GEq(__e, let__13545, symstring)

var ifres15492 Obj

if True == tmp15513 {
tmp15493 := GTl(__e, let__13544)

tmp15494 := Call2(__e, SymFn(symshen_4lazyderef), tmp15493, V5363)


let__13546 := tmp15494
_ = let__13546

tmp15512 := GEq(__e, let__13546, Nil)

var ifres15495 Obj

if True == tmp15512 {
tmp15496 := GTl(__e, let__13533)

let__13547 := tmp15496
_ = let__13547

tmp15497 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15497

tmp15498 := Call2(__e, SymFn(symshen_4deref), let__13543, V5363)


tmp15499 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp15500 := GEq(__e, tmp15498, tmp15499)

tmp15501 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15502 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15503 := GCons(__e, symstring, Nil)

tmp15504 := GCons(__e, let__13543, tmp15503)

tmp15505 := GCons(__e, let__13538, tmp15504)

tmp15506 := GCons(__e, symstring, Nil)

tmp15507 := GCons(__e, let__13543, tmp15506)

tmp15508 := GCons(__e, let__13540, tmp15507)

tmp15509 := GCons(__e, tmp15508, let__13547)

tmp15510 := GCons(__e, tmp15505, tmp15509)

__e.TailApply(SymFn(symshen_4l_1rules), tmp15510, V5361, True, V5363, V5364, let__13486, V5366)
return nil


panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V5363, V5364, let__13486, tmp15502)


panic("unreachable")
})

tmp15511 := Call5(__e, SymFn(symwhen), tmp15500, V5363, V5364, let__13486, tmp15501)


ifres15495 = tmp15511


} else {
ifres15495 = False


}

ifres15492 = ifres15495


} else {
ifres15492 = False


}

ifres15489 = ifres15492


} else {
ifres15489 = False


}

ifres15485 = ifres15489


} else {
ifres15485 = False


}

ifres15482 = ifres15485


} else {
ifres15482 = False


}

ifres15478 = ifres15482


} else {
ifres15478 = False


}

ifres15474 = ifres15478


} else {
ifres15474 = False


}

ifres15471 = ifres15474


} else {
ifres15471 = False


}

ifres15468 = ifres15471


} else {
ifres15468 = False


}

ifres15465 = ifres15468


} else {
ifres15465 = False


}

ifres15462 = ifres15465


} else {
ifres15462 = False


}

ifres15460 = ifres15462


} else {
ifres15460 = False


}

let__13532 := ifres15460
_ = let__13532

tmp15635 := GEq(__e, let__13532, False)

if True == tmp15635 {
tmp15602 := Call1(__e, SymFn(symshen_4unlocked_2), V5364)


var ifres15524 Obj

if True == tmp15602 {
tmp15525 := Call2(__e, SymFn(symshen_4lazyderef), V5360, V5363)


let__13549 := tmp15525
_ = let__13549

tmp15601 := GConsP(__e, let__13549)

var ifres15526 Obj

if True == tmp15601 {
tmp15527 := GHd(__e, let__13549)

tmp15528 := Call2(__e, SymFn(symshen_4lazyderef), tmp15527, V5363)


let__13550 := tmp15528
_ = let__13550

tmp15600 := GConsP(__e, let__13550)

var ifres15529 Obj

if True == tmp15600 {
tmp15530 := GHd(__e, let__13550)

tmp15531 := Call2(__e, SymFn(symshen_4lazyderef), tmp15530, V5363)


let__13551 := tmp15531
_ = let__13551

tmp15599 := GConsP(__e, let__13551)

var ifres15532 Obj

if True == tmp15599 {
tmp15533 := GHd(__e, let__13551)

tmp15534 := Call2(__e, SymFn(symshen_4lazyderef), tmp15533, V5363)


let__13552 := tmp15534
_ = let__13552

tmp15598 := GEq(__e, let__13552, sym_8v)

var ifres15535 Obj

if True == tmp15598 {
tmp15536 := GTl(__e, let__13551)

tmp15537 := Call2(__e, SymFn(symshen_4lazyderef), tmp15536, V5363)


let__13553 := tmp15537
_ = let__13553

tmp15597 := GConsP(__e, let__13553)

var ifres15538 Obj

if True == tmp15597 {
tmp15539 := GHd(__e, let__13553)

let__13554 := tmp15539
_ = let__13554

tmp15540 := GTl(__e, let__13553)

tmp15541 := Call2(__e, SymFn(symshen_4lazyderef), tmp15540, V5363)


let__13555 := tmp15541
_ = let__13555

tmp15596 := GConsP(__e, let__13555)

var ifres15542 Obj

if True == tmp15596 {
tmp15543 := GHd(__e, let__13555)

let__13556 := tmp15543
_ = let__13556

tmp15544 := GTl(__e, let__13555)

tmp15545 := Call2(__e, SymFn(symshen_4lazyderef), tmp15544, V5363)


let__13557 := tmp15545
_ = let__13557

tmp15595 := GEq(__e, let__13557, Nil)

var ifres15546 Obj

if True == tmp15595 {
tmp15547 := GTl(__e, let__13550)

tmp15548 := Call2(__e, SymFn(symshen_4lazyderef), tmp15547, V5363)


let__13558 := tmp15548
_ = let__13558

tmp15594 := GConsP(__e, let__13558)

var ifres15549 Obj

if True == tmp15594 {
tmp15550 := GHd(__e, let__13558)

let__13559 := tmp15550
_ = let__13559

tmp15551 := GTl(__e, let__13558)

tmp15552 := Call2(__e, SymFn(symshen_4lazyderef), tmp15551, V5363)


let__13560 := tmp15552
_ = let__13560

tmp15593 := GConsP(__e, let__13560)

var ifres15553 Obj

if True == tmp15593 {
tmp15554 := GHd(__e, let__13560)

tmp15555 := Call2(__e, SymFn(symshen_4lazyderef), tmp15554, V5363)


let__13561 := tmp15555
_ = let__13561

tmp15592 := GConsP(__e, let__13561)

var ifres15556 Obj

if True == tmp15592 {
tmp15557 := GHd(__e, let__13561)

tmp15558 := Call2(__e, SymFn(symshen_4lazyderef), tmp15557, V5363)


let__13562 := tmp15558
_ = let__13562

tmp15591 := GEq(__e, let__13562, symvector)

var ifres15559 Obj

if True == tmp15591 {
tmp15560 := GTl(__e, let__13561)

tmp15561 := Call2(__e, SymFn(symshen_4lazyderef), tmp15560, V5363)


let__13563 := tmp15561
_ = let__13563

tmp15590 := GConsP(__e, let__13563)

var ifres15562 Obj

if True == tmp15590 {
tmp15563 := GHd(__e, let__13563)

let__13564 := tmp15563
_ = let__13564

tmp15564 := GTl(__e, let__13563)

tmp15565 := Call2(__e, SymFn(symshen_4lazyderef), tmp15564, V5363)


let__13565 := tmp15565
_ = let__13565

tmp15589 := GEq(__e, let__13565, Nil)

var ifres15566 Obj

if True == tmp15589 {
tmp15567 := GTl(__e, let__13560)

tmp15568 := Call2(__e, SymFn(symshen_4lazyderef), tmp15567, V5363)


let__13566 := tmp15568
_ = let__13566

tmp15588 := GEq(__e, let__13566, Nil)

var ifres15569 Obj

if True == tmp15588 {
tmp15570 := GTl(__e, let__13549)

let__13567 := tmp15570
_ = let__13567

tmp15571 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15571

tmp15572 := Call2(__e, SymFn(symshen_4deref), let__13559, V5363)


tmp15573 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp15574 := GEq(__e, tmp15572, tmp15573)

tmp15575 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15576 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15577 := GCons(__e, let__13564, Nil)

tmp15578 := GCons(__e, let__13559, tmp15577)

tmp15579 := GCons(__e, let__13554, tmp15578)

tmp15580 := GCons(__e, let__13564, Nil)

tmp15581 := GCons(__e, symvector, tmp15580)

tmp15582 := GCons(__e, tmp15581, Nil)

tmp15583 := GCons(__e, let__13559, tmp15582)

tmp15584 := GCons(__e, let__13556, tmp15583)

tmp15585 := GCons(__e, tmp15584, let__13567)

tmp15586 := GCons(__e, tmp15579, tmp15585)

__e.TailApply(SymFn(symshen_4l_1rules), tmp15586, V5361, True, V5363, V5364, let__13486, V5366)
return nil


panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V5363, V5364, let__13486, tmp15576)


panic("unreachable")
})

tmp15587 := Call5(__e, SymFn(symwhen), tmp15574, V5363, V5364, let__13486, tmp15575)


ifres15569 = tmp15587


} else {
ifres15569 = False


}

ifres15566 = ifres15569


} else {
ifres15566 = False


}

ifres15562 = ifres15566


} else {
ifres15562 = False


}

ifres15559 = ifres15562


} else {
ifres15559 = False


}

ifres15556 = ifres15559


} else {
ifres15556 = False


}

ifres15553 = ifres15556


} else {
ifres15553 = False


}

ifres15549 = ifres15553


} else {
ifres15549 = False


}

ifres15546 = ifres15549


} else {
ifres15546 = False


}

ifres15542 = ifres15546


} else {
ifres15542 = False


}

ifres15538 = ifres15542


} else {
ifres15538 = False


}

ifres15535 = ifres15538


} else {
ifres15535 = False


}

ifres15532 = ifres15535


} else {
ifres15532 = False


}

ifres15529 = ifres15532


} else {
ifres15529 = False


}

ifres15526 = ifres15529


} else {
ifres15526 = False


}

ifres15524 = ifres15526


} else {
ifres15524 = False


}

let__13548 := ifres15524
_ = let__13548

tmp15633 := GEq(__e, let__13548, False)

if True == tmp15633 {
tmp15629 := Call1(__e, SymFn(symshen_4unlocked_2), V5364)


var ifres15603 Obj

if True == tmp15629 {
tmp15604 := Call2(__e, SymFn(symshen_4lazyderef), V5360, V5363)


let__13569 := tmp15604
_ = let__13569

tmp15628 := GConsP(__e, let__13569)

var ifres15605 Obj

if True == tmp15628 {
tmp15606 := GHd(__e, let__13569)

let__13570 := tmp15606
_ = let__13570

tmp15607 := GTl(__e, let__13569)

let__13571 := tmp15607
_ = let__13571

tmp15608 := Call2(__e, SymFn(symshen_4lazyderef), V5361, V5363)


let__13572 := tmp15608
_ = let__13572

tmp15609 := MakeNative1(func(__e *ControlFlow, Z5455 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5456 Obj) Obj {
tmp15610 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15610

tmp15611 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4l_1rules), let__13571, Z5456, V5362, V5363, V5364, let__13486, V5366)
return nil
panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), Z5455, let__13570, V5363, V5364, let__13486, tmp15611)


panic("unreachable")
})
panic("unreachable")
})

let__13573 := tmp15609
_ = let__13573

tmp15627 := GConsP(__e, let__13572)

var ifres15612 Obj

if True == tmp15627 {
tmp15613 := GHd(__e, let__13572)

let__13574 := tmp15613
_ = let__13574

tmp15614 := GTl(__e, let__13572)

let__13575 := tmp15614
_ = let__13575

tmp15615 := Call1(__e, let__13573, let__13574)


tmp15616 := Call1(__e, tmp15615, let__13575)


ifres15612 = tmp15616


} else {
tmp15626 := Call1(__e, SymFn(symshen_4pvar_2), let__13572)


var ifres15617 Obj

if True == tmp15626 {
tmp15618 := Call1(__e, SymFn(symshen_4newpv), V5363)


let__13576 := tmp15618
_ = let__13576

tmp15619 := Call1(__e, SymFn(symshen_4newpv), V5363)


let__13577 := tmp15619
_ = let__13577

tmp15620 := GCons(__e, let__13576, let__13577)

tmp15621 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15622 := Call1(__e, let__13573, let__13576)


return TailCall1(__e, tmp15622, let__13577)


panic("unreachable")
})

tmp15623 := Call4(__e, SymFn(symshen_4bind_b), let__13572, tmp15620, V5363, tmp15621)


tmp15624 := Call2(__e, SymFn(symshen_4gc), V5363, tmp15623)


tmp15625 := Call2(__e, SymFn(symshen_4gc), V5363, tmp15624)


ifres15617 = tmp15625


} else {
ifres15617 = False


}

ifres15612 = ifres15617


}

ifres15605 = ifres15612


} else {
ifres15605 = False


}

ifres15603 = ifres15605


} else {
ifres15603 = False


}

let__13568 := ifres15603
_ = let__13568

tmp15631 := GEq(__e, let__13568, False)

if True == tmp15631 {
return TailCall2(__e, SymFn(symshen_4unlock), V5364, let__13486)
} else {
return let__13568
}


} else {
return let__13548
}


} else {
return let__13532
}


} else {
return let__13510
}


} else {
return let__13490
}


} else {
return let__13487
}


panic("unreachable")
}())
}, 7)

tmp15642 := Call2(__e, ns2_1set, symshen_4l_1rules, tmp15286)


_ = tmp15642

tmp15643 := MakeNative6(func(__e *ControlFlow, V5461, V5462, V5463, V5464, V5465, V5466 Obj) Obj {
let__13578 := GAdd(__e, V5465, MakeInteger(1))
_ = let__13578

tmp15683 := Call1(__e, SymFn(symshen_4unlocked_2), V5464)


var ifres15645 Obj

if True == tmp15683 {
tmp15646 := Call2(__e, SymFn(symshen_4lazyderef), V5461, V5463)


let__13580 := tmp15646
_ = let__13580

tmp15682 := GConsP(__e, let__13580)

var ifres15647 Obj

if True == tmp15682 {
tmp15648 := GHd(__e, let__13580)

tmp15649 := Call2(__e, SymFn(symshen_4lazyderef), tmp15648, V5463)


let__13581 := tmp15649
_ = let__13581

tmp15681 := GEq(__e, let__13581, symdefine)

var ifres15650 Obj

if True == tmp15681 {
tmp15651 := GTl(__e, let__13580)

tmp15652 := Call2(__e, SymFn(symshen_4lazyderef), tmp15651, V5463)


let__13582 := tmp15652
_ = let__13582

tmp15680 := GConsP(__e, let__13582)

var ifres15653 Obj

if True == tmp15680 {
tmp15654 := GHd(__e, let__13582)

let__13583 := tmp15654
_ = let__13583

tmp15655 := GTl(__e, let__13582)

let__13584 := tmp15655
_ = let__13584

tmp15656 := Call1(__e, SymFn(symshen_4newpv), V5463)


let__13585 := tmp15656
_ = let__13585

tmp15657 := Call1(__e, SymFn(symshen_4newpv), V5463)


let__13586 := tmp15657
_ = let__13586

tmp15658 := Call1(__e, SymFn(symshen_4newpv), V5463)


let__13587 := tmp15658
_ = let__13587

tmp15659 := Call1(__e, SymFn(symshen_4newpv), V5463)


let__13588 := tmp15659
_ = let__13588

tmp15660 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp15660

tmp15661 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15662 := GCons(__e, let__13583, let__13584)

tmp15663 := Call1(__e, SymFn(symshen_4sigxrules), tmp15662)


tmp15664 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15665 := Call2(__e, SymFn(symshen_4lazyderef), let__13585, V5463)


tmp15666 := Call1(__e, SymFn(symfst), tmp15665)


tmp15667 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15668 := Call2(__e, SymFn(symshen_4lazyderef), let__13585, V5463)


tmp15669 := Call1(__e, SymFn(symsnd), tmp15668)


tmp15670 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15671 := Call2(__e, SymFn(symshen_4deref), let__13588, V5463)


tmp15672 := Call1(__e, SymFn(symshen_4freshen_1sig), tmp15671)


tmp15673 := MakeNative0(func(__e *ControlFlow) Obj {
tmp15674 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall6(__e, SymFn(symis), let__13588, V5462, V5463, V5464, let__13578, V5466)
panic("unreachable")
})

__e.TailApply(SymFn(symshen_4t_d_1rules), let__13583, let__13586, let__13587, MakeInteger(1), V5463, V5464, let__13578, tmp15674)
return nil


panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), let__13587, tmp15672, V5463, V5464, let__13578, tmp15673)


panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), let__13586, tmp15669, V5463, V5464, let__13578, tmp15670)


panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), let__13588, tmp15666, V5463, V5464, let__13578, tmp15667)


panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), let__13585, tmp15663, V5463, V5464, let__13578, tmp15664)


panic("unreachable")
})

tmp15675 := Call4(__e, SymFn(symshen_4cut), V5463, V5464, let__13578, tmp15661)


tmp15676 := Call2(__e, SymFn(symshen_4gc), V5463, tmp15675)


tmp15677 := Call2(__e, SymFn(symshen_4gc), V5463, tmp15676)


tmp15678 := Call2(__e, SymFn(symshen_4gc), V5463, tmp15677)


tmp15679 := Call2(__e, SymFn(symshen_4gc), V5463, tmp15678)


ifres15653 = tmp15679


} else {
ifres15653 = False


}

ifres15650 = ifres15653


} else {
ifres15650 = False


}

ifres15647 = ifres15650


} else {
ifres15647 = False


}

ifres15645 = ifres15647


} else {
ifres15645 = False


}

let__13579 := ifres15645
_ = let__13579

tmp15685 := GEq(__e, let__13579, False)

if True == tmp15685 {
return TailCall2(__e, SymFn(symshen_4unlock), V5464, let__13578)
} else {
return let__13579
}


panic("unreachable")
})

tmp15686 := Call2(__e, ns2_1set, symshen_4t_d, tmp15643)


_ = tmp15686

tmp15687 := MakeNative1(func(__e *ControlFlow, V5478 Obj) Obj {
tmp15688 := MakeNative1(func(__e *ControlFlow, Z5480 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4_5sig_drules_6), Z5480)
panic("unreachable")
})

tmp15689 := Call2(__e, SymFn(symcompile), tmp15688, V5478)


let__13589 := tmp15689
_ = let__13589

tmp15690 := Call1(__e, SymFn(symfst), let__13589)


tmp15691 := MakeNative1(func(__e *ControlFlow, Z5481 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4unmark_1rule_1custom_1patterns), Z5481)
panic("unreachable")
})

tmp15692 := Call1(__e, SymFn(symsnd), let__13589)


tmp15693 := Call2(__e, SymFn(symmap), tmp15691, tmp15692)


return TailCall2(__e, SymFn(sym_8p), tmp15690, tmp15693)


panic("unreachable")
})

tmp15694 := Call2(__e, ns2_1set, symshen_4sigxrules, tmp15687)


_ = tmp15694

tmp15695 := MakeNative1(func(__e *ControlFlow, V5482 Obj) Obj {
tmp15701 := Call1(__e, SymFn(symtuple_2), V5482)


if True == tmp15701 {
tmp15696 := MakeNative1(func(__e *ControlFlow, Z5483 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4unmark_1custom_1pattern), Z5483)
panic("unreachable")
})

tmp15697 := Call1(__e, SymFn(symfst), V5482)


tmp15698 := Call2(__e, SymFn(symmap), tmp15696, tmp15697)


tmp15699 := Call1(__e, SymFn(symsnd), V5482)


return TailCall2(__e, SymFn(sym_8p), tmp15698, tmp15699)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4unmark_1rule_1custom_1patterns)
}


panic("unreachable")
})

tmp15702 := Call2(__e, ns2_1set, symshen_4unmark_1rule_1custom_1patterns, tmp15695)


_ = tmp15702

tmp15703 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V5484 := __self1
_ = V5484
tmp15734 := GConsP(__e, V5484)

var ifres15715 Obj

if True == tmp15734 {
tmp15732 := GHd(__e, V5484)

tmp15733 := GEq(__e, sym_8p, tmp15732)

var ifres15716 Obj

if True == tmp15733 {
tmp15730 := GTl(__e, V5484)

tmp15731 := GConsP(__e, tmp15730)

var ifres15717 Obj

if True == tmp15731 {
tmp15727 := GTl(__e, V5484)

tmp15728 := GHd(__e, tmp15727)

tmp15729 := GEq(__e, symshen_4custom_1pattern, tmp15728)

var ifres15718 Obj

if True == tmp15729 {
tmp15724 := GTl(__e, V5484)

tmp15725 := GTl(__e, tmp15724)

tmp15726 := GConsP(__e, tmp15725)

var ifres15719 Obj

if True == tmp15726 {
tmp15720 := GTl(__e, V5484)

tmp15721 := GTl(__e, tmp15720)

tmp15722 := GTl(__e, tmp15721)

tmp15723 := GEq(__e, Nil, tmp15722)

ifres15719 = tmp15723


} else {
ifres15719 = False


}

ifres15718 = ifres15719


} else {
ifres15718 = False


}

ifres15717 = ifres15718


} else {
ifres15717 = False


}

ifres15716 = ifres15717


} else {
ifres15716 = False


}

ifres15715 = ifres15716


} else {
ifres15715 = False


}

if True == ifres15715 {
tmp15704 := GTl(__e, V5484)

tmp15705 := GTl(__e, tmp15704)

tmp15706 := GHd(__e, tmp15705)

tmp15707 := Call1(__e, SymFn(symshen_4curry), tmp15706)


if SymFn(symshen_4unmark_1custom_1pattern) == __self {
__self1 = tmp15707
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4unmark_1custom_1pattern), tmp15707)


} else {
tmp15713 := GConsP(__e, V5484)

if True == tmp15713 {
tmp15708 := GHd(__e, V5484)

tmp15709 := Call1(__e, SymFn(symshen_4unmark_1custom_1pattern), tmp15708)


tmp15710 := GTl(__e, V5484)

tmp15711 := Call1(__e, SymFn(symshen_4unmark_1custom_1pattern), tmp15710)


return GCons(__e, tmp15709, tmp15711)


} else {
return V5484
}


}


panic("unreachable")
})
return __self
})()

tmp15735 := Call2(__e, ns2_1set, symshen_4unmark_1custom_1pattern, tmp15703)


_ = tmp15735

tmp15736 := MakeNative1(func(__e *ControlFlow, V5485 Obj) Obj {
tmp15763 := GConsP(__e, V5485)

var ifres15737 Obj

if True == tmp15763 {
tmp15738 := Call1(__e, SymFn(symtail), V5485)


let__13591 := tmp15738
_ = let__13591

tmp15761 := Call2(__e, SymFn(symshen_4hds_a_2), let__13591, sym_i)


var ifres15739 Obj

if True == tmp15761 {
tmp15740 := Call1(__e, SymFn(symtail), let__13591)


let__13592 := tmp15740
_ = let__13592

tmp15741 := Call1(__e, SymFn(symshen_4_5signature_6), let__13592)


let__13593 := tmp15741
_ = let__13593

tmp15759 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13593)


var ifres15742 Obj

if True == tmp15759 {
tmp15743 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15742 = tmp15743


} else {
tmp15744 := Call1(__e, SymFn(symshen_4_5_1out), let__13593)


let__13594 := tmp15744
_ = let__13594

tmp15745 := Call1(__e, SymFn(symshen_4in_1_6), let__13593)


let__13595 := tmp15745
_ = let__13595

tmp15758 := Call2(__e, SymFn(symshen_4hds_a_2), let__13595, sym_j)


var ifres15746 Obj

if True == tmp15758 {
tmp15747 := Call1(__e, SymFn(symtail), let__13595)


let__13596 := tmp15747
_ = let__13596

tmp15748 := Call1(__e, SymFn(symshen_4_5rules_d_6), let__13596)


let__13597 := tmp15748
_ = let__13597

tmp15756 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13597)


var ifres15749 Obj

if True == tmp15756 {
tmp15750 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15749 = tmp15750


} else {
tmp15751 := Call1(__e, SymFn(symshen_4_5_1out), let__13597)


let__13598 := tmp15751
_ = let__13598

tmp15752 := Call1(__e, SymFn(symshen_4in_1_6), let__13597)


let__13599 := tmp15752
_ = let__13599

tmp15753 := Call1(__e, SymFn(symshen_4rectify_1type), let__13594)


let__13600 := tmp15753
_ = let__13600

tmp15754 := Call2(__e, SymFn(sym_8p), let__13600, let__13598)


tmp15755 := Call2(__e, SymFn(symshen_4comb), let__13599, tmp15754)


ifres15749 = tmp15755


}

ifres15746 = ifres15749


} else {
tmp15757 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15746 = tmp15757


}

ifres15742 = ifres15746


}

ifres15739 = ifres15742


} else {
tmp15760 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15739 = tmp15760


}

ifres15737 = ifres15739


} else {
tmp15762 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15737 = tmp15762


}

let__13590 := ifres15737
_ = let__13590

tmp15765 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13590)


if True == tmp15765 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__13590
}


panic("unreachable")
})

tmp15766 := Call2(__e, ns2_1set, symshen_4_5sig_drules_6, tmp15736)


_ = tmp15766

tmp15767 := MakeNative1(func(__e *ControlFlow, V5497 Obj) Obj {
tmp15768 := Call1(__e, SymFn(symshen_4extract_1vars), V5497)


let__13601 := tmp15768
_ = let__13601

tmp15769 := MakeNative1(func(__e *ControlFlow, Z5500 Obj) Obj {
tmp15770 := Call2(__e, SymFn(symconcat), sym_e, Z5500)


tmp15771 := Call1(__e, SymFn(symshen_4freshterm), tmp15770)


return GCons(__e, Z5500, tmp15771)


panic("unreachable")
})

tmp15772 := Call2(__e, SymFn(symmap), tmp15769, let__13601)


let__13602 := tmp15772
_ = let__13602

return TailCall2(__e, SymFn(symshen_4freshen_1type), let__13602, V5497)


panic("unreachable")
})

tmp15773 := Call2(__e, ns2_1set, symshen_4freshen_1sig, tmp15767)


_ = tmp15773

tmp15774 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V5501 := __self1
_ = V5501
V5502 := __self2
_ = V5502
tmp15787 := GEq(__e, Nil, V5501)

if True == tmp15787 {
return V5502
} else {
tmp15785 := GConsP(__e, V5501)

var ifres15782 Obj

if True == tmp15785 {
tmp15783 := GHd(__e, V5501)

tmp15784 := GConsP(__e, tmp15783)

ifres15782 = tmp15784


} else {
ifres15782 = False


}

if True == ifres15782 {
tmp15775 := GTl(__e, V5501)

tmp15776 := GHd(__e, V5501)

tmp15777 := GTl(__e, tmp15776)

tmp15778 := GHd(__e, V5501)

tmp15779 := GHd(__e, tmp15778)

tmp15780 := Call3(__e, SymFn(symsubst), tmp15777, tmp15779, V5502)


if SymFn(symshen_4freshen_1type) == __self {
__self1, __self2 = tmp15775, tmp15780
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4freshen_1type), tmp15775, tmp15780)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4freshen_1type)
}


}


panic("unreachable")
})
return __self
})()

tmp15788 := Call2(__e, ns2_1set, symshen_4freshen_1type, tmp15774)


_ = tmp15788

tmp15789 := MakeNative1(func(__e *ControlFlow, V5503 Obj) Obj {
tmp15790 := Call1(__e, SymFn(symshen_4_5rule_d_6), V5503)


let__13604 := tmp15790
_ = let__13604

tmp15803 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13604)


var ifres15791 Obj

if True == tmp15803 {
tmp15792 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15791 = tmp15792


} else {
tmp15793 := Call1(__e, SymFn(symshen_4_5_1out), let__13604)


let__13605 := tmp15793
_ = let__13605

tmp15794 := Call1(__e, SymFn(symshen_4in_1_6), let__13604)


let__13606 := tmp15794
_ = let__13606

tmp15795 := Call1(__e, SymFn(symshen_4_5rules_d_6), let__13606)


let__13607 := tmp15795
_ = let__13607

tmp15802 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13607)


var ifres15796 Obj

if True == tmp15802 {
tmp15797 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15796 = tmp15797


} else {
tmp15798 := Call1(__e, SymFn(symshen_4_5_1out), let__13607)


let__13608 := tmp15798
_ = let__13608

tmp15799 := Call1(__e, SymFn(symshen_4in_1_6), let__13607)


let__13609 := tmp15799
_ = let__13609

tmp15800 := GCons(__e, let__13605, let__13608)

tmp15801 := Call2(__e, SymFn(symshen_4comb), let__13609, tmp15800)


ifres15796 = tmp15801


}

ifres15791 = ifres15796


}

let__13603 := ifres15791
_ = let__13603

tmp15815 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13603)


if True == tmp15815 {
tmp15804 := Call1(__e, SymFn(symshen_4_5rule_d_6), V5503)


let__13611 := tmp15804
_ = let__13611

tmp15811 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13611)


var ifres15805 Obj

if True == tmp15811 {
tmp15806 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15805 = tmp15806


} else {
tmp15807 := Call1(__e, SymFn(symshen_4_5_1out), let__13611)


let__13612 := tmp15807
_ = let__13612

tmp15808 := Call1(__e, SymFn(symshen_4in_1_6), let__13611)


let__13613 := tmp15808
_ = let__13613

tmp15809 := GCons(__e, let__13612, Nil)

tmp15810 := Call2(__e, SymFn(symshen_4comb), let__13613, tmp15809)


ifres15805 = tmp15810


}

let__13610 := ifres15805
_ = let__13610

tmp15813 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13610)


if True == tmp15813 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__13610
}


} else {
return let__13603
}


panic("unreachable")
})

tmp15816 := Call2(__e, ns2_1set, symshen_4_5rules_d_6, tmp15789)


_ = tmp15816

tmp15817 := MakeNative1(func(__e *ControlFlow, V5515 Obj) Obj {
tmp15818 := Call1(__e, SymFn(symshen_4_5patterns_6), V5515)


let__13615 := tmp15818
_ = let__13615

tmp15846 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13615)


var ifres15819 Obj

if True == tmp15846 {
tmp15820 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15819 = tmp15820


} else {
tmp15821 := Call1(__e, SymFn(symshen_4_5_1out), let__13615)


let__13616 := tmp15821
_ = let__13616

tmp15822 := Call1(__e, SymFn(symshen_4in_1_6), let__13615)


let__13617 := tmp15822
_ = let__13617

tmp15845 := Call2(__e, SymFn(symshen_4hds_a_2), let__13617, sym_1_6)


var ifres15823 Obj

if True == tmp15845 {
tmp15824 := Call1(__e, SymFn(symtail), let__13617)


let__13618 := tmp15824
_ = let__13618

tmp15843 := GConsP(__e, let__13618)

var ifres15825 Obj

if True == tmp15843 {
tmp15826 := Call1(__e, SymFn(symhead), let__13618)


let__13619 := tmp15826
_ = let__13619

tmp15827 := Call1(__e, SymFn(symtail), let__13618)


let__13620 := tmp15827
_ = let__13620

tmp15841 := Call2(__e, SymFn(symshen_4hds_a_2), let__13620, symwhere)


var ifres15828 Obj

if True == tmp15841 {
tmp15829 := Call1(__e, SymFn(symtail), let__13620)


let__13621 := tmp15829
_ = let__13621

tmp15839 := GConsP(__e, let__13621)

var ifres15830 Obj

if True == tmp15839 {
tmp15831 := Call1(__e, SymFn(symhead), let__13621)


let__13622 := tmp15831
_ = let__13622

tmp15832 := Call1(__e, SymFn(symtail), let__13621)


let__13623 := tmp15832
_ = let__13623

tmp15833 := GCons(__e, let__13619, Nil)

tmp15834 := GCons(__e, let__13622, tmp15833)

tmp15835 := GCons(__e, symwhere, tmp15834)

tmp15836 := Call2(__e, SymFn(sym_8p), let__13616, tmp15835)


tmp15837 := Call2(__e, SymFn(symshen_4comb), let__13623, tmp15836)


ifres15830 = tmp15837


} else {
tmp15838 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15830 = tmp15838


}

ifres15828 = ifres15830


} else {
tmp15840 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15828 = tmp15840


}

ifres15825 = ifres15828


} else {
tmp15842 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15825 = tmp15842


}

ifres15823 = ifres15825


} else {
tmp15844 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15823 = tmp15844


}

ifres15819 = ifres15823


}

let__13614 := ifres15819
_ = let__13614

tmp15919 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13614)


if True == tmp15919 {
tmp15847 := Call1(__e, SymFn(symshen_4_5patterns_6), V5515)


let__13625 := tmp15847
_ = let__13625

tmp15876 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13625)


var ifres15848 Obj

if True == tmp15876 {
tmp15849 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15848 = tmp15849


} else {
tmp15850 := Call1(__e, SymFn(symshen_4_5_1out), let__13625)


let__13626 := tmp15850
_ = let__13626

tmp15851 := Call1(__e, SymFn(symshen_4in_1_6), let__13625)


let__13627 := tmp15851
_ = let__13627

tmp15875 := Call2(__e, SymFn(symshen_4hds_a_2), let__13627, sym_5_1)


var ifres15852 Obj

if True == tmp15875 {
tmp15853 := Call1(__e, SymFn(symtail), let__13627)


let__13628 := tmp15853
_ = let__13628

tmp15873 := GConsP(__e, let__13628)

var ifres15854 Obj

if True == tmp15873 {
tmp15855 := Call1(__e, SymFn(symhead), let__13628)


let__13629 := tmp15855
_ = let__13629

tmp15856 := Call1(__e, SymFn(symtail), let__13628)


let__13630 := tmp15856
_ = let__13630

tmp15871 := Call2(__e, SymFn(symshen_4hds_a_2), let__13630, symwhere)


var ifres15857 Obj

if True == tmp15871 {
tmp15858 := Call1(__e, SymFn(symtail), let__13630)


let__13631 := tmp15858
_ = let__13631

tmp15869 := GConsP(__e, let__13631)

var ifres15859 Obj

if True == tmp15869 {
tmp15860 := Call1(__e, SymFn(symhead), let__13631)


let__13632 := tmp15860
_ = let__13632

tmp15861 := Call1(__e, SymFn(symtail), let__13631)


let__13633 := tmp15861
_ = let__13633

tmp15862 := GCons(__e, let__13629, Nil)

tmp15863 := GCons(__e, let__13632, tmp15862)

tmp15864 := GCons(__e, symwhere, tmp15863)

tmp15865 := Call1(__e, SymFn(symshen_4correct), tmp15864)


tmp15866 := Call2(__e, SymFn(sym_8p), let__13626, tmp15865)


tmp15867 := Call2(__e, SymFn(symshen_4comb), let__13633, tmp15866)


ifres15859 = tmp15867


} else {
tmp15868 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15859 = tmp15868


}

ifres15857 = ifres15859


} else {
tmp15870 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15857 = tmp15870


}

ifres15854 = ifres15857


} else {
tmp15872 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15854 = tmp15872


}

ifres15852 = ifres15854


} else {
tmp15874 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15852 = tmp15874


}

ifres15848 = ifres15852


}

let__13624 := ifres15848
_ = let__13624

tmp15917 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13624)


if True == tmp15917 {
tmp15877 := Call1(__e, SymFn(symshen_4_5patterns_6), V5515)


let__13635 := tmp15877
_ = let__13635

tmp15894 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13635)


var ifres15878 Obj

if True == tmp15894 {
tmp15879 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15878 = tmp15879


} else {
tmp15880 := Call1(__e, SymFn(symshen_4_5_1out), let__13635)


let__13636 := tmp15880
_ = let__13636

tmp15881 := Call1(__e, SymFn(symshen_4in_1_6), let__13635)


let__13637 := tmp15881
_ = let__13637

tmp15893 := Call2(__e, SymFn(symshen_4hds_a_2), let__13637, sym_5_1)


var ifres15882 Obj

if True == tmp15893 {
tmp15883 := Call1(__e, SymFn(symtail), let__13637)


let__13638 := tmp15883
_ = let__13638

tmp15891 := GConsP(__e, let__13638)

var ifres15884 Obj

if True == tmp15891 {
tmp15885 := Call1(__e, SymFn(symhead), let__13638)


let__13639 := tmp15885
_ = let__13639

tmp15886 := Call1(__e, SymFn(symtail), let__13638)


let__13640 := tmp15886
_ = let__13640

tmp15887 := Call1(__e, SymFn(symshen_4correct), let__13639)


tmp15888 := Call2(__e, SymFn(sym_8p), let__13636, tmp15887)


tmp15889 := Call2(__e, SymFn(symshen_4comb), let__13640, tmp15888)


ifres15884 = tmp15889


} else {
tmp15890 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15884 = tmp15890


}

ifres15882 = ifres15884


} else {
tmp15892 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15882 = tmp15892


}

ifres15878 = ifres15882


}

let__13634 := ifres15878
_ = let__13634

tmp15915 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13634)


if True == tmp15915 {
tmp15895 := Call1(__e, SymFn(symshen_4_5patterns_6), V5515)


let__13642 := tmp15895
_ = let__13642

tmp15911 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13642)


var ifres15896 Obj

if True == tmp15911 {
tmp15897 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15896 = tmp15897


} else {
tmp15898 := Call1(__e, SymFn(symshen_4_5_1out), let__13642)


let__13643 := tmp15898
_ = let__13643

tmp15899 := Call1(__e, SymFn(symshen_4in_1_6), let__13642)


let__13644 := tmp15899
_ = let__13644

tmp15910 := Call2(__e, SymFn(symshen_4hds_a_2), let__13644, sym_1_6)


var ifres15900 Obj

if True == tmp15910 {
tmp15901 := Call1(__e, SymFn(symtail), let__13644)


let__13645 := tmp15901
_ = let__13645

tmp15908 := GConsP(__e, let__13645)

var ifres15902 Obj

if True == tmp15908 {
tmp15903 := Call1(__e, SymFn(symhead), let__13645)


let__13646 := tmp15903
_ = let__13646

tmp15904 := Call1(__e, SymFn(symtail), let__13645)


let__13647 := tmp15904
_ = let__13647

tmp15905 := Call2(__e, SymFn(sym_8p), let__13643, let__13646)


tmp15906 := Call2(__e, SymFn(symshen_4comb), let__13647, tmp15905)


ifres15902 = tmp15906


} else {
tmp15907 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15902 = tmp15907


}

ifres15900 = ifres15902


} else {
tmp15909 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres15900 = tmp15909


}

ifres15896 = ifres15900


}

let__13641 := ifres15896
_ = let__13641

tmp15913 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__13641)


if True == tmp15913 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__13641
}


} else {
return let__13634
}


} else {
return let__13624
}


} else {
return let__13614
}


panic("unreachable")
})

tmp15920 := Call2(__e, ns2_1set, symshen_4_5rule_d_6, tmp15817)


_ = tmp15920

tmp15921 := MakeNative1(func(__e *ControlFlow, V5550 Obj) Obj {
tmp16052 := GConsP(__e, V5550)

var ifres16005 Obj

if True == tmp16052 {
tmp16050 := GHd(__e, V5550)

tmp16051 := GEq(__e, symwhere, tmp16050)

var ifres16006 Obj

if True == tmp16051 {
tmp16048 := GTl(__e, V5550)

tmp16049 := GConsP(__e, tmp16048)

var ifres16007 Obj

if True == tmp16049 {
tmp16045 := GTl(__e, V5550)

tmp16046 := GTl(__e, tmp16045)

tmp16047 := GConsP(__e, tmp16046)

var ifres16008 Obj

if True == tmp16047 {
tmp16041 := GTl(__e, V5550)

tmp16042 := GTl(__e, tmp16041)

tmp16043 := GHd(__e, tmp16042)

tmp16044 := GConsP(__e, tmp16043)

var ifres16009 Obj

if True == tmp16044 {
tmp16036 := GTl(__e, V5550)

tmp16037 := GTl(__e, tmp16036)

tmp16038 := GHd(__e, tmp16037)

tmp16039 := GHd(__e, tmp16038)

tmp16040 := GEq(__e, symfail_1if, tmp16039)

var ifres16010 Obj

if True == tmp16040 {
tmp16031 := GTl(__e, V5550)

tmp16032 := GTl(__e, tmp16031)

tmp16033 := GHd(__e, tmp16032)

tmp16034 := GTl(__e, tmp16033)

tmp16035 := GConsP(__e, tmp16034)

var ifres16011 Obj

if True == tmp16035 {
tmp16025 := GTl(__e, V5550)

tmp16026 := GTl(__e, tmp16025)

tmp16027 := GHd(__e, tmp16026)

tmp16028 := GTl(__e, tmp16027)

tmp16029 := GTl(__e, tmp16028)

tmp16030 := GConsP(__e, tmp16029)

var ifres16012 Obj

if True == tmp16030 {
tmp16018 := GTl(__e, V5550)

tmp16019 := GTl(__e, tmp16018)

tmp16020 := GHd(__e, tmp16019)

tmp16021 := GTl(__e, tmp16020)

tmp16022 := GTl(__e, tmp16021)

tmp16023 := GTl(__e, tmp16022)

tmp16024 := GEq(__e, Nil, tmp16023)

var ifres16013 Obj

if True == tmp16024 {
tmp16014 := GTl(__e, V5550)

tmp16015 := GTl(__e, tmp16014)

tmp16016 := GTl(__e, tmp16015)

tmp16017 := GEq(__e, Nil, tmp16016)

ifres16013 = tmp16017


} else {
ifres16013 = False


}

ifres16012 = ifres16013


} else {
ifres16012 = False


}

ifres16011 = ifres16012


} else {
ifres16011 = False


}

ifres16010 = ifres16011


} else {
ifres16010 = False


}

ifres16009 = ifres16010


} else {
ifres16009 = False


}

ifres16008 = ifres16009


} else {
ifres16008 = False


}

ifres16007 = ifres16008


} else {
ifres16007 = False


}

ifres16006 = ifres16007


} else {
ifres16006 = False


}

ifres16005 = ifres16006


} else {
ifres16005 = False


}

if True == ifres16005 {
tmp15922 := GTl(__e, V5550)

tmp15923 := GHd(__e, tmp15922)

tmp15924 := GTl(__e, V5550)

tmp15925 := GTl(__e, tmp15924)

tmp15926 := GHd(__e, tmp15925)

tmp15927 := GTl(__e, tmp15926)

tmp15928 := GCons(__e, tmp15927, Nil)

tmp15929 := GCons(__e, symnot, tmp15928)

tmp15930 := GCons(__e, tmp15929, Nil)

tmp15931 := GCons(__e, tmp15923, tmp15930)

tmp15932 := GCons(__e, symand, tmp15931)

tmp15933 := GTl(__e, V5550)

tmp15934 := GTl(__e, tmp15933)

tmp15935 := GHd(__e, tmp15934)

tmp15936 := GTl(__e, tmp15935)

tmp15937 := GTl(__e, tmp15936)

tmp15938 := GCons(__e, tmp15932, tmp15937)

return GCons(__e, symwhere, tmp15938)


} else {
tmp16003 := GConsP(__e, V5550)

var ifres15988 Obj

if True == tmp16003 {
tmp16001 := GHd(__e, V5550)

tmp16002 := GEq(__e, symwhere, tmp16001)

var ifres15989 Obj

if True == tmp16002 {
tmp15999 := GTl(__e, V5550)

tmp16000 := GConsP(__e, tmp15999)

var ifres15990 Obj

if True == tmp16000 {
tmp15996 := GTl(__e, V5550)

tmp15997 := GTl(__e, tmp15996)

tmp15998 := GConsP(__e, tmp15997)

var ifres15991 Obj

if True == tmp15998 {
tmp15992 := GTl(__e, V5550)

tmp15993 := GTl(__e, tmp15992)

tmp15994 := GTl(__e, tmp15993)

tmp15995 := GEq(__e, Nil, tmp15994)

ifres15991 = tmp15995


} else {
ifres15991 = False


}

ifres15990 = ifres15991


} else {
ifres15990 = False


}

ifres15989 = ifres15990


} else {
ifres15989 = False


}

ifres15988 = ifres15989


} else {
ifres15988 = False


}

if True == ifres15988 {
tmp15939 := GTl(__e, V5550)

tmp15940 := GHd(__e, tmp15939)

tmp15941 := GTl(__e, V5550)

tmp15942 := GTl(__e, tmp15941)

tmp15943 := GHd(__e, tmp15942)

tmp15944 := GCons(__e, symfail, Nil)

tmp15945 := GCons(__e, tmp15944, Nil)

tmp15946 := GCons(__e, tmp15943, tmp15945)

tmp15947 := GCons(__e, sym_a_a, tmp15946)

tmp15948 := GCons(__e, tmp15947, Nil)

tmp15949 := GCons(__e, symnot, tmp15948)

tmp15950 := GCons(__e, tmp15949, Nil)

tmp15951 := GCons(__e, tmp15940, tmp15950)

tmp15952 := GCons(__e, symand, tmp15951)

tmp15953 := GTl(__e, V5550)

tmp15954 := GTl(__e, tmp15953)

tmp15955 := GCons(__e, tmp15952, tmp15954)

return GCons(__e, symwhere, tmp15955)


} else {
tmp15986 := GConsP(__e, V5550)

var ifres15971 Obj

if True == tmp15986 {
tmp15984 := GHd(__e, V5550)

tmp15985 := GEq(__e, symfail_1if, tmp15984)

var ifres15972 Obj

if True == tmp15985 {
tmp15982 := GTl(__e, V5550)

tmp15983 := GConsP(__e, tmp15982)

var ifres15973 Obj

if True == tmp15983 {
tmp15979 := GTl(__e, V5550)

tmp15980 := GTl(__e, tmp15979)

tmp15981 := GConsP(__e, tmp15980)

var ifres15974 Obj

if True == tmp15981 {
tmp15975 := GTl(__e, V5550)

tmp15976 := GTl(__e, tmp15975)

tmp15977 := GTl(__e, tmp15976)

tmp15978 := GEq(__e, Nil, tmp15977)

ifres15974 = tmp15978


} else {
ifres15974 = False


}

ifres15973 = ifres15974


} else {
ifres15973 = False


}

ifres15972 = ifres15973


} else {
ifres15972 = False


}

ifres15971 = ifres15972


} else {
ifres15971 = False


}

if True == ifres15971 {
tmp15956 := GTl(__e, V5550)

tmp15957 := GCons(__e, tmp15956, Nil)

tmp15958 := GCons(__e, symnot, tmp15957)

tmp15959 := GTl(__e, V5550)

tmp15960 := GTl(__e, tmp15959)

tmp15961 := GCons(__e, tmp15958, tmp15960)

return GCons(__e, symwhere, tmp15961)


} else {
tmp15962 := GCons(__e, symfail, Nil)

tmp15963 := GCons(__e, tmp15962, Nil)

tmp15964 := GCons(__e, V5550, tmp15963)

tmp15965 := GCons(__e, sym_a_a, tmp15964)

tmp15966 := GCons(__e, tmp15965, Nil)

tmp15967 := GCons(__e, symnot, tmp15966)

tmp15968 := GCons(__e, V5550, Nil)

tmp15969 := GCons(__e, tmp15967, tmp15968)

return GCons(__e, symwhere, tmp15969)


}


}


}


panic("unreachable")
})

tmp16053 := Call2(__e, ns2_1set, symshen_4correct, tmp15921)


_ = tmp16053

tmp16054 := MakeNative(func(__e *ControlFlow) {
V5551 := __e.Get(1)
V5552 := __e.Get(2)
V5553 := __e.Get(3)
V5554 := __e.Get(4)
V5555 := __e.Get(5)
V5556 := __e.Get(6)
V5557 := __e.Get(7)
V5558 := __e.Get(8)
__e.ReturnDirect(func() Obj {
let__13648 := GAdd(__e, V5557, MakeInteger(1))
_ = let__13648

tmp16062 := Call1(__e, SymFn(symshen_4unlocked_2), V5556)


var ifres16056 Obj

if True == tmp16062 {
tmp16057 := Call2(__e, SymFn(symshen_4lazyderef), V5552, V5555)


let__13650 := tmp16057
_ = let__13650

tmp16061 := GEq(__e, let__13650, Nil)

var ifres16058 Obj

if True == tmp16061 {
tmp16059 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16059

tmp16060 := Call1(__e, SymFn(symthaw), V5558)


ifres16058 = tmp16060


} else {
ifres16058 = False


}

ifres16056 = ifres16058


} else {
ifres16056 = False


}

let__13649 := ifres16056
_ = let__13649

tmp16087 := GEq(__e, let__13649, False)

if True == tmp16087 {
tmp16083 := Call1(__e, SymFn(symshen_4unlocked_2), V5556)


var ifres16063 Obj

if True == tmp16083 {
tmp16064 := Call2(__e, SymFn(symshen_4lazyderef), V5552, V5555)


let__13652 := tmp16064
_ = let__13652

tmp16082 := GConsP(__e, let__13652)

var ifres16065 Obj

if True == tmp16082 {
tmp16066 := GHd(__e, let__13652)

let__13653 := tmp16066
_ = let__13653

tmp16067 := GTl(__e, let__13652)

let__13654 := tmp16067
_ = let__13654

tmp16068 := Call1(__e, SymFn(symshen_4newpv), V5555)


let__13655 := tmp16068
_ = let__13655

tmp16069 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16069

tmp16070 := Call2(__e, SymFn(symshen_4deref), let__13653, V5555)


tmp16071 := Call1(__e, SymFn(symshen_4freshen_1rule), tmp16070)


tmp16072 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16073 := Call2(__e, SymFn(symshen_4lazyderef), let__13655, V5555)


tmp16074 := Call1(__e, SymFn(symfst), tmp16073)


tmp16075 := Call2(__e, SymFn(symshen_4lazyderef), let__13655, V5555)


tmp16076 := Call1(__e, SymFn(symsnd), tmp16075)


tmp16077 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16078 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4t_d_1rules), V5551, let__13654, V5553, GAdd(__e, V5554, MakeInteger(1)), V5555, V5556, let__13648, V5558)
return nil


panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V5555, V5556, let__13648, tmp16078)


panic("unreachable")
})

__e.TailApply(SymFn(symshen_4t_d_1rule), V5551, V5554, tmp16074, tmp16076, V5553, V5555, V5556, let__13648, tmp16077)
return nil


panic("unreachable")
})

tmp16080 := Call6(__e, SymFn(symbind), let__13655, tmp16071, V5555, V5556, let__13648, tmp16072)


tmp16081 := Call2(__e, SymFn(symshen_4gc), V5555, tmp16080)


ifres16065 = tmp16081


} else {
ifres16065 = False


}

ifres16063 = ifres16065


} else {
ifres16063 = False


}

let__13651 := ifres16063
_ = let__13651

tmp16085 := GEq(__e, let__13651, False)

if True == tmp16085 {
return TailCall2(__e, SymFn(symshen_4unlock), V5556, let__13648)
} else {
return let__13651
}


} else {
return let__13649
}


panic("unreachable")
}())
}, 8)

tmp16088 := Call2(__e, ns2_1set, symshen_4t_d_1rules, tmp16054)


_ = tmp16088

tmp16089 := MakeNative1(func(__e *ControlFlow, V5567 Obj) Obj {
tmp16100 := Call1(__e, SymFn(symtuple_2), V5567)


if True == tmp16100 {
tmp16090 := Call1(__e, SymFn(symfst), V5567)


tmp16091 := Call1(__e, SymFn(symshen_4extract_1vars), tmp16090)


let__13656 := tmp16091
_ = let__13656

tmp16092 := MakeNative1(func(__e *ControlFlow, Z5570 Obj) Obj {
tmp16093 := Call1(__e, SymFn(symshen_4freshterm), Z5570)


return GCons(__e, Z5570, tmp16093)


panic("unreachable")
})

tmp16094 := Call2(__e, SymFn(symmap), tmp16092, let__13656)


let__13657 := tmp16094
_ = let__13657

tmp16095 := Call1(__e, SymFn(symfst), V5567)


tmp16096 := Call2(__e, SymFn(symshen_4freshen), let__13657, tmp16095)


tmp16097 := Call1(__e, SymFn(symsnd), V5567)


tmp16098 := Call2(__e, SymFn(symshen_4freshen), let__13657, tmp16097)


return TailCall2(__e, SymFn(sym_8p), tmp16096, tmp16098)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4freshen_1rule)
}


panic("unreachable")
})

tmp16101 := Call2(__e, ns2_1set, symshen_4freshen_1rule, tmp16089)


_ = tmp16101

tmp16102 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V5571 := __self1
_ = V5571
V5572 := __self2
_ = V5572
tmp16115 := GEq(__e, Nil, V5571)

if True == tmp16115 {
return V5572
} else {
tmp16113 := GConsP(__e, V5571)

var ifres16110 Obj

if True == tmp16113 {
tmp16111 := GHd(__e, V5571)

tmp16112 := GConsP(__e, tmp16111)

ifres16110 = tmp16112


} else {
ifres16110 = False


}

if True == ifres16110 {
tmp16103 := GTl(__e, V5571)

tmp16104 := GHd(__e, V5571)

tmp16105 := GHd(__e, tmp16104)

tmp16106 := GHd(__e, V5571)

tmp16107 := GTl(__e, tmp16106)

tmp16108 := Call3(__e, SymFn(symshen_4beta), tmp16105, tmp16107, V5572)


if SymFn(symshen_4freshen) == __self {
__self1, __self2 = tmp16103, tmp16108
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4freshen), tmp16103, tmp16108)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4freshen)
}


}


panic("unreachable")
})
return __self
})()

tmp16116 := Call2(__e, ns2_1set, symshen_4freshen, tmp16102)


_ = tmp16116

tmp16117 := MakeNative(func(__e *ControlFlow) {
V5573 := __e.Get(1)
V5574 := __e.Get(2)
V5575 := __e.Get(3)
V5576 := __e.Get(4)
V5577 := __e.Get(5)
V5578 := __e.Get(6)
V5579 := __e.Get(7)
V5580 := __e.Get(8)
V5581 := __e.Get(9)
__e.ReturnDirect(func() Obj {
tmp16121 := Call1(__e, SymFn(symshen_4unlocked_2), V5579)


var ifres16118 Obj

if True == tmp16121 {
tmp16119 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16119

tmp16120 := Call(__e, SymFn(symshen_4t_d_1rule_1h), V5575, V5576, V5577, V5578, V5579, V5580, V5581)


ifres16118 = tmp16120


} else {
ifres16118 = False


}

let__13658 := ifres16118
_ = let__13658

tmp16133 := GEq(__e, let__13658, False)

if True == tmp16133 {
tmp16131 := Call1(__e, SymFn(symshen_4unlocked_2), V5579)


if True == tmp16131 {
tmp16122 := Call1(__e, SymFn(symshen_4newpv), V5578)


let__13659 := tmp16122
_ = let__13659

tmp16123 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16123

tmp16124 := Call3(__e, SymFn(symshen_4app), V5573, MakeString("\n"), symshen_4a)


tmp16126 := Call3(__e, SymFn(symshen_4app), V5574, PrimGuard2(__e, symcn, PrimStringConcat, MakeString(" of "), tmp16124), symshen_4a)


tmp16128 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("type error in rule "), tmp16126))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("type error in rule "), tmp16126)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()

tmp16129 := Call6(__e, SymFn(symbind), let__13659, tmp16128, V5578, V5579, V5580, V5581)


return TailCall2(__e, SymFn(symshen_4gc), V5578, tmp16129)


} else {
return False
}


} else {
return let__13658
}


panic("unreachable")
}())
}, 9)

tmp16134 := Call2(__e, ns2_1set, symshen_4t_d_1rule, tmp16117)


_ = tmp16134

tmp16135 := MakeNative(func(__e *ControlFlow) {
V5584 := __e.Get(1)
V5585 := __e.Get(2)
V5586 := __e.Get(3)
V5587 := __e.Get(4)
V5588 := __e.Get(5)
V5589 := __e.Get(6)
V5590 := __e.Get(7)
__e.ReturnDirect(func() Obj {
let__13660 := GAdd(__e, V5589, MakeInteger(1))
_ = let__13660

tmp16160 := Call1(__e, SymFn(symshen_4unlocked_2), V5588)


var ifres16137 Obj

if True == tmp16160 {
tmp16138 := Call2(__e, SymFn(symshen_4lazyderef), V5584, V5587)


let__13662 := tmp16138
_ = let__13662

tmp16159 := GEq(__e, let__13662, Nil)

var ifres16139 Obj

if True == tmp16159 {
tmp16140 := Call2(__e, SymFn(symshen_4lazyderef), V5586, V5587)


let__13663 := tmp16140
_ = let__13663

tmp16158 := GConsP(__e, let__13663)

var ifres16141 Obj

if True == tmp16158 {
tmp16142 := GHd(__e, let__13663)

tmp16143 := Call2(__e, SymFn(symshen_4lazyderef), tmp16142, V5587)


let__13664 := tmp16143
_ = let__13664

tmp16157 := GEq(__e, let__13664, sym_1_1_6)

var ifres16144 Obj

if True == tmp16157 {
tmp16145 := GTl(__e, let__13663)

tmp16146 := Call2(__e, SymFn(symshen_4lazyderef), tmp16145, V5587)


let__13665 := tmp16146
_ = let__13665

tmp16156 := GConsP(__e, let__13665)

var ifres16147 Obj

if True == tmp16156 {
tmp16148 := GHd(__e, let__13665)

let__13666 := tmp16148
_ = let__13666

tmp16149 := GTl(__e, let__13665)

tmp16150 := Call2(__e, SymFn(symshen_4lazyderef), tmp16149, V5587)


let__13667 := tmp16150
_ = let__13667

tmp16155 := GEq(__e, let__13667, Nil)

var ifres16151 Obj

if True == tmp16155 {
tmp16152 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16152

tmp16153 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4t_d_1correct), V5585, let__13666, Nil, V5587, V5588, let__13660, V5590)
return nil
panic("unreachable")
})

tmp16154 := Call4(__e, SymFn(symshen_4cut), V5587, V5588, let__13660, tmp16153)


ifres16151 = tmp16154


} else {
ifres16151 = False


}

ifres16147 = ifres16151


} else {
ifres16147 = False


}

ifres16144 = ifres16147


} else {
ifres16144 = False


}

ifres16141 = ifres16144


} else {
ifres16141 = False


}

ifres16139 = ifres16141


} else {
ifres16139 = False


}

ifres16137 = ifres16139


} else {
ifres16137 = False


}

let__13661 := ifres16137
_ = let__13661

tmp16179 := GEq(__e, let__13661, False)

if True == tmp16179 {
tmp16175 := Call1(__e, SymFn(symshen_4unlocked_2), V5588)


var ifres16161 Obj

if True == tmp16175 {
tmp16162 := Call1(__e, SymFn(symshen_4newpv), V5587)


let__13669 := tmp16162
_ = let__13669

tmp16163 := Call1(__e, SymFn(symshen_4newpv), V5587)


let__13670 := tmp16163
_ = let__13670

tmp16164 := Call1(__e, SymFn(symshen_4newpv), V5587)


let__13671 := tmp16164
_ = let__13671

tmp16165 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16165

tmp16166 := Call1(__e, SymFn(symshen_4freshterms), V5584)


tmp16167 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16168 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16169 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16170 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4t_d_1correct), V5585, let__13670, let__13671, V5587, V5588, let__13660, V5590)
return nil
panic("unreachable")
})

__e.TailApply(SymFn(symshen_4myassume), V5584, V5586, let__13671, V5587, V5588, let__13660, tmp16170)
return nil


panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V5587, V5588, let__13660, tmp16169)


panic("unreachable")
})

__e.TailApply(SymFn(symshen_4t_d_1integrity), V5584, V5586, let__13669, let__13670, V5587, V5588, let__13660, tmp16168)
return nil


panic("unreachable")
})

tmp16171 := Call6(__e, SymFn(symshen_4p_1hyps), tmp16166, let__13669, V5587, V5588, let__13660, tmp16167)


tmp16172 := Call2(__e, SymFn(symshen_4gc), V5587, tmp16171)


tmp16173 := Call2(__e, SymFn(symshen_4gc), V5587, tmp16172)


tmp16174 := Call2(__e, SymFn(symshen_4gc), V5587, tmp16173)


ifres16161 = tmp16174


} else {
ifres16161 = False


}

let__13668 := ifres16161
_ = let__13668

tmp16177 := GEq(__e, let__13668, False)

if True == tmp16177 {
return TailCall2(__e, SymFn(symshen_4unlock), V5588, let__13660)
} else {
return let__13668
}


} else {
return let__13661
}


panic("unreachable")
}())
}, 7)

tmp16180 := Call2(__e, ns2_1set, symshen_4t_d_1rule_1h, tmp16135)


_ = tmp16180

tmp16181 := MakeNative(func(__e *ControlFlow) {
V5603 := __e.Get(1)
V5604 := __e.Get(2)
V5605 := __e.Get(3)
V5606 := __e.Get(4)
V5607 := __e.Get(5)
V5608 := __e.Get(6)
V5609 := __e.Get(7)
__e.ReturnDirect(func() Obj {
tmp16195 := Call1(__e, SymFn(symshen_4unlocked_2), V5607)


var ifres16182 Obj

if True == tmp16195 {
tmp16183 := Call2(__e, SymFn(symshen_4lazyderef), V5603, V5606)


let__13673 := tmp16183
_ = let__13673

tmp16194 := GEq(__e, let__13673, Nil)

var ifres16184 Obj

if True == tmp16194 {
tmp16185 := Call2(__e, SymFn(symshen_4lazyderef), V5605, V5606)


let__13674 := tmp16185
_ = let__13674

tmp16186 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16187 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16187

return TailCall1(__e, SymFn(symthaw), V5609)


panic("unreachable")
})

let__13675 := tmp16186
_ = let__13675

tmp16193 := GEq(__e, let__13674, Nil)

var ifres16188 Obj

if True == tmp16193 {
tmp16189 := Call1(__e, SymFn(symthaw), let__13675)


ifres16188 = tmp16189


} else {
tmp16192 := Call1(__e, SymFn(symshen_4pvar_2), let__13674)


var ifres16190 Obj

if True == tmp16192 {
tmp16191 := Call4(__e, SymFn(symshen_4bind_b), let__13674, Nil, V5606, let__13675)


ifres16190 = tmp16191


} else {
ifres16190 = False


}

ifres16188 = ifres16190


}

ifres16184 = ifres16188


} else {
ifres16184 = False


}

ifres16182 = ifres16184


} else {
ifres16182 = False


}

let__13672 := ifres16182
_ = let__13672

tmp16314 := GEq(__e, let__13672, False)

if True == tmp16314 {
tmp16312 := Call1(__e, SymFn(symshen_4unlocked_2), V5607)


if True == tmp16312 {
tmp16196 := Call2(__e, SymFn(symshen_4lazyderef), V5603, V5606)


let__13676 := tmp16196
_ = let__13676

tmp16310 := GConsP(__e, let__13676)

if True == tmp16310 {
tmp16197 := GHd(__e, let__13676)

let__13677 := tmp16197
_ = let__13677

tmp16198 := GTl(__e, let__13676)

let__13678 := tmp16198
_ = let__13678

tmp16199 := Call2(__e, SymFn(symshen_4lazyderef), V5604, V5606)


let__13679 := tmp16199
_ = let__13679

tmp16308 := GConsP(__e, let__13679)

if True == tmp16308 {
tmp16200 := GHd(__e, let__13679)

let__13680 := tmp16200
_ = let__13680

tmp16201 := GTl(__e, let__13679)

tmp16202 := Call2(__e, SymFn(symshen_4lazyderef), tmp16201, V5606)


let__13681 := tmp16202
_ = let__13681

tmp16306 := GConsP(__e, let__13681)

if True == tmp16306 {
tmp16203 := GHd(__e, let__13681)

tmp16204 := Call2(__e, SymFn(symshen_4lazyderef), tmp16203, V5606)


let__13682 := tmp16204
_ = let__13682

tmp16304 := GEq(__e, let__13682, sym_1_1_6)

if True == tmp16304 {
tmp16205 := GTl(__e, let__13681)

tmp16206 := Call2(__e, SymFn(symshen_4lazyderef), tmp16205, V5606)


let__13683 := tmp16206
_ = let__13683

tmp16302 := GConsP(__e, let__13683)

if True == tmp16302 {
tmp16207 := GHd(__e, let__13683)

let__13684 := tmp16207
_ = let__13684

tmp16208 := GTl(__e, let__13683)

tmp16209 := Call2(__e, SymFn(symshen_4lazyderef), tmp16208, V5606)


let__13685 := tmp16209
_ = let__13685

tmp16300 := GEq(__e, let__13685, Nil)

if True == tmp16300 {
tmp16210 := Call2(__e, SymFn(symshen_4lazyderef), V5605, V5606)


let__13686 := tmp16210
_ = let__13686

tmp16211 := MakeNative1(func(__e *ControlFlow, Z5626 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5627 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5628 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5629 Obj) Obj {
tmp16212 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16212

tmp16213 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16214 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16215 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp16216 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4myassume), let__13678, let__13684, Z5629, V5606, V5607, V5608, V5609)
return nil
panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), Z5627, tmp16215, V5606, V5607, V5608, tmp16216)


panic("unreachable")
})

return TailCall6(__e, SymFn(symis_b), let__13677, Z5626, V5606, V5607, V5608, tmp16214)


panic("unreachable")
})

return TailCall6(__e, SymFn(symis_b), let__13680, Z5628, V5606, V5607, V5608, tmp16213)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

let__13687 := tmp16211
_ = let__13687

tmp16298 := GConsP(__e, let__13686)

if True == tmp16298 {
tmp16217 := GHd(__e, let__13686)

tmp16218 := Call2(__e, SymFn(symshen_4lazyderef), tmp16217, V5606)


let__13688 := tmp16218
_ = let__13688

tmp16219 := MakeNative1(func(__e *ControlFlow, Z5632 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5633 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5634 Obj) Obj {
tmp16220 := GTl(__e, let__13686)

let__13690 := tmp16220
_ = let__13690

tmp16221 := Call1(__e, let__13687, Z5632)


tmp16222 := Call1(__e, tmp16221, Z5633)


tmp16223 := Call1(__e, tmp16222, Z5634)


return TailCall1(__e, tmp16223, let__13690)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

let__13689 := tmp16219
_ = let__13689

tmp16278 := GConsP(__e, let__13688)

if True == tmp16278 {
tmp16224 := GHd(__e, let__13688)

let__13691 := tmp16224
_ = let__13691

tmp16225 := GTl(__e, let__13688)

tmp16226 := Call2(__e, SymFn(symshen_4lazyderef), tmp16225, V5606)


let__13692 := tmp16226
_ = let__13692

tmp16227 := MakeNative1(func(__e *ControlFlow, Z5639 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5640 Obj) Obj {
tmp16228 := Call1(__e, let__13689, let__13691)


tmp16229 := Call1(__e, tmp16228, Z5639)


return TailCall1(__e, tmp16229, Z5640)


panic("unreachable")
})
panic("unreachable")
})

let__13693 := tmp16227
_ = let__13693

tmp16262 := GConsP(__e, let__13692)

if True == tmp16262 {
tmp16230 := GHd(__e, let__13692)

let__13694 := tmp16230
_ = let__13694

tmp16231 := GTl(__e, let__13692)

tmp16232 := Call2(__e, SymFn(symshen_4lazyderef), tmp16231, V5606)


let__13695 := tmp16232
_ = let__13695

tmp16233 := MakeNative1(func(__e *ControlFlow, Z5644 Obj) Obj {
tmp16234 := Call1(__e, let__13693, let__13694)


return TailCall1(__e, tmp16234, Z5644)


panic("unreachable")
})

let__13696 := tmp16233
_ = let__13696

tmp16250 := GConsP(__e, let__13695)

if True == tmp16250 {
tmp16235 := GHd(__e, let__13695)

let__13697 := tmp16235
_ = let__13697

tmp16236 := GTl(__e, let__13695)

tmp16237 := Call2(__e, SymFn(symshen_4lazyderef), tmp16236, V5606)


let__13698 := tmp16237
_ = let__13698

tmp16238 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13696, let__13697)
panic("unreachable")
})

let__13699 := tmp16238
_ = let__13699

tmp16242 := GEq(__e, let__13698, Nil)

if True == tmp16242 {
return TailCall1(__e, SymFn(symthaw), let__13699)
} else {
tmp16240 := Call1(__e, SymFn(symshen_4pvar_2), let__13698)


if True == tmp16240 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__13698, Nil, V5606, let__13699)
} else {
return False
}


}


} else {
tmp16248 := Call1(__e, SymFn(symshen_4pvar_2), let__13695)


if True == tmp16248 {
tmp16243 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13700 := tmp16243
_ = let__13700

tmp16244 := GCons(__e, let__13700, Nil)

tmp16245 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13696, let__13700)
panic("unreachable")
})

tmp16246 := Call4(__e, SymFn(symshen_4bind_b), let__13695, tmp16244, V5606, tmp16245)


return TailCall2(__e, SymFn(symshen_4gc), V5606, tmp16246)


} else {
return False
}


}


} else {
tmp16260 := Call1(__e, SymFn(symshen_4pvar_2), let__13692)


if True == tmp16260 {
tmp16251 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13701 := tmp16251
_ = let__13701

tmp16252 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13702 := tmp16252
_ = let__13702

tmp16253 := GCons(__e, let__13702, Nil)

tmp16254 := GCons(__e, let__13701, tmp16253)

tmp16255 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16256 := Call1(__e, let__13693, let__13701)


return TailCall1(__e, tmp16256, let__13702)


panic("unreachable")
})

tmp16257 := Call4(__e, SymFn(symshen_4bind_b), let__13692, tmp16254, V5606, tmp16255)


tmp16258 := Call2(__e, SymFn(symshen_4gc), V5606, tmp16257)


return TailCall2(__e, SymFn(symshen_4gc), V5606, tmp16258)


} else {
return False
}


}


} else {
tmp16276 := Call1(__e, SymFn(symshen_4pvar_2), let__13688)


if True == tmp16276 {
tmp16263 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13703 := tmp16263
_ = let__13703

tmp16264 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13704 := tmp16264
_ = let__13704

tmp16265 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13705 := tmp16265
_ = let__13705

tmp16266 := GCons(__e, let__13705, Nil)

tmp16267 := GCons(__e, let__13704, tmp16266)

tmp16268 := GCons(__e, let__13703, tmp16267)

tmp16269 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16270 := Call1(__e, let__13689, let__13703)


tmp16271 := Call1(__e, tmp16270, let__13704)


return TailCall1(__e, tmp16271, let__13705)


panic("unreachable")
})

tmp16272 := Call4(__e, SymFn(symshen_4bind_b), let__13688, tmp16268, V5606, tmp16269)


tmp16273 := Call2(__e, SymFn(symshen_4gc), V5606, tmp16272)


tmp16274 := Call2(__e, SymFn(symshen_4gc), V5606, tmp16273)


return TailCall2(__e, SymFn(symshen_4gc), V5606, tmp16274)


} else {
return False
}


}


} else {
tmp16296 := Call1(__e, SymFn(symshen_4pvar_2), let__13686)


if True == tmp16296 {
tmp16279 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13706 := tmp16279
_ = let__13706

tmp16280 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13707 := tmp16280
_ = let__13707

tmp16281 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13708 := tmp16281
_ = let__13708

tmp16282 := Call1(__e, SymFn(symshen_4newpv), V5606)


let__13709 := tmp16282
_ = let__13709

tmp16283 := GCons(__e, let__13708, Nil)

tmp16284 := GCons(__e, let__13707, tmp16283)

tmp16285 := GCons(__e, let__13706, tmp16284)

tmp16286 := GCons(__e, tmp16285, let__13709)

tmp16287 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16288 := Call1(__e, let__13687, let__13706)


tmp16289 := Call1(__e, tmp16288, let__13707)


tmp16290 := Call1(__e, tmp16289, let__13708)


return TailCall1(__e, tmp16290, let__13709)


panic("unreachable")
})

tmp16291 := Call4(__e, SymFn(symshen_4bind_b), let__13686, tmp16286, V5606, tmp16287)


tmp16292 := Call2(__e, SymFn(symshen_4gc), V5606, tmp16291)


tmp16293 := Call2(__e, SymFn(symshen_4gc), V5606, tmp16292)


tmp16294 := Call2(__e, SymFn(symshen_4gc), V5606, tmp16293)


return TailCall2(__e, SymFn(symshen_4gc), V5606, tmp16294)


} else {
return False
}


}


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return let__13672
}


panic("unreachable")
}())
}, 7)

tmp16315 := Call2(__e, ns2_1set, symshen_4myassume, tmp16181)


_ = tmp16315

tmp16316 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V5660 := __self1
_ = V5660
tmp16337 := GEq(__e, Nil, V5660)

if True == tmp16337 {
return Nil
} else {
tmp16335 := GConsP(__e, V5660)

var ifres16332 Obj

if True == tmp16335 {
tmp16333 := GHd(__e, V5660)

tmp16334 := GConsP(__e, tmp16333)

ifres16332 = tmp16334


} else {
ifres16332 = False


}

if True == ifres16332 {
tmp16317 := GHd(__e, V5660)

tmp16318 := GTl(__e, V5660)

tmp16319 := Call2(__e, SymFn(symappend), tmp16317, tmp16318)


if SymFn(symshen_4freshterms) == __self {
__self1 = tmp16319
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4freshterms), tmp16319)


} else {
tmp16330 := GConsP(__e, V5660)

var ifres16327 Obj

if True == tmp16330 {
tmp16328 := GHd(__e, V5660)

tmp16329 := Call1(__e, SymFn(symshen_4freshterm_2), tmp16328)


ifres16327 = tmp16329


} else {
ifres16327 = False


}

if True == ifres16327 {
tmp16320 := GHd(__e, V5660)

tmp16321 := GTl(__e, V5660)

tmp16322 := Call1(__e, SymFn(symshen_4freshterms), tmp16321)


return TailCall2(__e, SymFn(symadjoin), tmp16320, tmp16322)


} else {
tmp16325 := GConsP(__e, V5660)

if True == tmp16325 {
tmp16323 := GTl(__e, V5660)

if SymFn(symshen_4freshterms) == __self {
__self1 = tmp16323
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4freshterms), tmp16323)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4freshterms)
}


}


}


}


panic("unreachable")
})
return __self
})()

tmp16338 := Call2(__e, ns2_1set, symshen_4freshterms, tmp16316)


_ = tmp16338

tmp16339 := MakeNative6(func(__e *ControlFlow, V5661, V5662, V5663, V5664, V5665, V5666 Obj) Obj {
tmp16353 := Call1(__e, SymFn(symshen_4unlocked_2), V5664)


var ifres16340 Obj

if True == tmp16353 {
tmp16341 := Call2(__e, SymFn(symshen_4lazyderef), V5661, V5663)


let__13711 := tmp16341
_ = let__13711

tmp16352 := GEq(__e, let__13711, Nil)

var ifres16342 Obj

if True == tmp16352 {
tmp16343 := Call2(__e, SymFn(symshen_4lazyderef), V5662, V5663)


let__13712 := tmp16343
_ = let__13712

tmp16344 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16345 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16345

return TailCall1(__e, SymFn(symthaw), V5666)


panic("unreachable")
})

let__13713 := tmp16344
_ = let__13713

tmp16351 := GEq(__e, let__13712, Nil)

var ifres16346 Obj

if True == tmp16351 {
tmp16347 := Call1(__e, SymFn(symthaw), let__13713)


ifres16346 = tmp16347


} else {
tmp16350 := Call1(__e, SymFn(symshen_4pvar_2), let__13712)


var ifres16348 Obj

if True == tmp16350 {
tmp16349 := Call4(__e, SymFn(symshen_4bind_b), let__13712, Nil, V5663, let__13713)


ifres16348 = tmp16349


} else {
ifres16348 = False


}

ifres16346 = ifres16348


}

ifres16342 = ifres16346


} else {
ifres16342 = False


}

ifres16340 = ifres16342


} else {
ifres16340 = False


}

let__13710 := ifres16340
_ = let__13710

tmp16450 := GEq(__e, let__13710, False)

if True == tmp16450 {
tmp16448 := Call1(__e, SymFn(symshen_4unlocked_2), V5664)


if True == tmp16448 {
tmp16354 := Call2(__e, SymFn(symshen_4lazyderef), V5661, V5663)


let__13714 := tmp16354
_ = let__13714

tmp16446 := GConsP(__e, let__13714)

if True == tmp16446 {
tmp16355 := GHd(__e, let__13714)

let__13715 := tmp16355
_ = let__13715

tmp16356 := GTl(__e, let__13714)

let__13716 := tmp16356
_ = let__13716

tmp16357 := Call2(__e, SymFn(symshen_4lazyderef), V5662, V5663)


let__13717 := tmp16357
_ = let__13717

tmp16358 := MakeNative1(func(__e *ControlFlow, Z5676 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5677 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5678 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5679 Obj) Obj {
tmp16359 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16359

tmp16360 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16361 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp16362 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall6(__e, SymFn(symshen_4p_1hyps), let__13716, Z5679, V5663, V5664, V5665, V5666)
panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), Z5677, tmp16361, V5663, V5664, V5665, tmp16362)


panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), Z5676, let__13715, V5663, V5664, V5665, tmp16360)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

let__13718 := tmp16358
_ = let__13718

tmp16444 := GConsP(__e, let__13717)

if True == tmp16444 {
tmp16363 := GHd(__e, let__13717)

tmp16364 := Call2(__e, SymFn(symshen_4lazyderef), tmp16363, V5663)


let__13719 := tmp16364
_ = let__13719

tmp16365 := MakeNative1(func(__e *ControlFlow, Z5682 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5683 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5684 Obj) Obj {
tmp16366 := GTl(__e, let__13717)

let__13721 := tmp16366
_ = let__13721

tmp16367 := Call1(__e, let__13718, Z5682)


tmp16368 := Call1(__e, tmp16367, Z5683)


tmp16369 := Call1(__e, tmp16368, Z5684)


return TailCall1(__e, tmp16369, let__13721)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

let__13720 := tmp16365
_ = let__13720

tmp16424 := GConsP(__e, let__13719)

if True == tmp16424 {
tmp16370 := GHd(__e, let__13719)

let__13722 := tmp16370
_ = let__13722

tmp16371 := GTl(__e, let__13719)

tmp16372 := Call2(__e, SymFn(symshen_4lazyderef), tmp16371, V5663)


let__13723 := tmp16372
_ = let__13723

tmp16373 := MakeNative1(func(__e *ControlFlow, Z5689 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z5690 Obj) Obj {
tmp16374 := Call1(__e, let__13720, let__13722)


tmp16375 := Call1(__e, tmp16374, Z5689)


return TailCall1(__e, tmp16375, Z5690)


panic("unreachable")
})
panic("unreachable")
})

let__13724 := tmp16373
_ = let__13724

tmp16408 := GConsP(__e, let__13723)

if True == tmp16408 {
tmp16376 := GHd(__e, let__13723)

let__13725 := tmp16376
_ = let__13725

tmp16377 := GTl(__e, let__13723)

tmp16378 := Call2(__e, SymFn(symshen_4lazyderef), tmp16377, V5663)


let__13726 := tmp16378
_ = let__13726

tmp16379 := MakeNative1(func(__e *ControlFlow, Z5694 Obj) Obj {
tmp16380 := Call1(__e, let__13724, let__13725)


return TailCall1(__e, tmp16380, Z5694)


panic("unreachable")
})

let__13727 := tmp16379
_ = let__13727

tmp16396 := GConsP(__e, let__13726)

if True == tmp16396 {
tmp16381 := GHd(__e, let__13726)

let__13728 := tmp16381
_ = let__13728

tmp16382 := GTl(__e, let__13726)

tmp16383 := Call2(__e, SymFn(symshen_4lazyderef), tmp16382, V5663)


let__13729 := tmp16383
_ = let__13729

tmp16384 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13727, let__13728)
panic("unreachable")
})

let__13730 := tmp16384
_ = let__13730

tmp16388 := GEq(__e, let__13729, Nil)

if True == tmp16388 {
return TailCall1(__e, SymFn(symthaw), let__13730)
} else {
tmp16386 := Call1(__e, SymFn(symshen_4pvar_2), let__13729)


if True == tmp16386 {
return TailCall4(__e, SymFn(symshen_4bind_b), let__13729, Nil, V5663, let__13730)
} else {
return False
}


}


} else {
tmp16394 := Call1(__e, SymFn(symshen_4pvar_2), let__13726)


if True == tmp16394 {
tmp16389 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13731 := tmp16389
_ = let__13731

tmp16390 := GCons(__e, let__13731, Nil)

tmp16391 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, let__13727, let__13731)
panic("unreachable")
})

tmp16392 := Call4(__e, SymFn(symshen_4bind_b), let__13726, tmp16390, V5663, tmp16391)


return TailCall2(__e, SymFn(symshen_4gc), V5663, tmp16392)


} else {
return False
}


}


} else {
tmp16406 := Call1(__e, SymFn(symshen_4pvar_2), let__13723)


if True == tmp16406 {
tmp16397 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13732 := tmp16397
_ = let__13732

tmp16398 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13733 := tmp16398
_ = let__13733

tmp16399 := GCons(__e, let__13733, Nil)

tmp16400 := GCons(__e, let__13732, tmp16399)

tmp16401 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16402 := Call1(__e, let__13724, let__13732)


return TailCall1(__e, tmp16402, let__13733)


panic("unreachable")
})

tmp16403 := Call4(__e, SymFn(symshen_4bind_b), let__13723, tmp16400, V5663, tmp16401)


tmp16404 := Call2(__e, SymFn(symshen_4gc), V5663, tmp16403)


return TailCall2(__e, SymFn(symshen_4gc), V5663, tmp16404)


} else {
return False
}


}


} else {
tmp16422 := Call1(__e, SymFn(symshen_4pvar_2), let__13719)


if True == tmp16422 {
tmp16409 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13734 := tmp16409
_ = let__13734

tmp16410 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13735 := tmp16410
_ = let__13735

tmp16411 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13736 := tmp16411
_ = let__13736

tmp16412 := GCons(__e, let__13736, Nil)

tmp16413 := GCons(__e, let__13735, tmp16412)

tmp16414 := GCons(__e, let__13734, tmp16413)

tmp16415 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16416 := Call1(__e, let__13720, let__13734)


tmp16417 := Call1(__e, tmp16416, let__13735)


return TailCall1(__e, tmp16417, let__13736)


panic("unreachable")
})

tmp16418 := Call4(__e, SymFn(symshen_4bind_b), let__13719, tmp16414, V5663, tmp16415)


tmp16419 := Call2(__e, SymFn(symshen_4gc), V5663, tmp16418)


tmp16420 := Call2(__e, SymFn(symshen_4gc), V5663, tmp16419)


return TailCall2(__e, SymFn(symshen_4gc), V5663, tmp16420)


} else {
return False
}


}


} else {
tmp16442 := Call1(__e, SymFn(symshen_4pvar_2), let__13717)


if True == tmp16442 {
tmp16425 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13737 := tmp16425
_ = let__13737

tmp16426 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13738 := tmp16426
_ = let__13738

tmp16427 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13739 := tmp16427
_ = let__13739

tmp16428 := Call1(__e, SymFn(symshen_4newpv), V5663)


let__13740 := tmp16428
_ = let__13740

tmp16429 := GCons(__e, let__13739, Nil)

tmp16430 := GCons(__e, let__13738, tmp16429)

tmp16431 := GCons(__e, let__13737, tmp16430)

tmp16432 := GCons(__e, tmp16431, let__13740)

tmp16433 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16434 := Call1(__e, let__13718, let__13737)


tmp16435 := Call1(__e, tmp16434, let__13738)


tmp16436 := Call1(__e, tmp16435, let__13739)


return TailCall1(__e, tmp16436, let__13740)


panic("unreachable")
})

tmp16437 := Call4(__e, SymFn(symshen_4bind_b), let__13717, tmp16432, V5663, tmp16433)


tmp16438 := Call2(__e, SymFn(symshen_4gc), V5663, tmp16437)


tmp16439 := Call2(__e, SymFn(symshen_4gc), V5663, tmp16438)


tmp16440 := Call2(__e, SymFn(symshen_4gc), V5663, tmp16439)


return TailCall2(__e, SymFn(symshen_4gc), V5663, tmp16440)


} else {
return False
}


}


} else {
return False
}


} else {
return False
}


} else {
return let__13710
}


panic("unreachable")
})

tmp16451 := Call2(__e, ns2_1set, symshen_4p_1hyps, tmp16339)


_ = tmp16451

tmp16452 := MakeNative(func(__e *ControlFlow) {
V5708 := __e.Get(1)
V5709 := __e.Get(2)
V5710 := __e.Get(3)
V5711 := __e.Get(4)
V5712 := __e.Get(5)
V5713 := __e.Get(6)
V5714 := __e.Get(7)
__e.ReturnDirect(func() Obj {
let__13741 := GAdd(__e, V5713, MakeInteger(1))
_ = let__13741

tmp16490 := Call1(__e, SymFn(symshen_4unlocked_2), V5712)


var ifres16454 Obj

if True == tmp16490 {
tmp16455 := Call2(__e, SymFn(symshen_4lazyderef), V5708, V5711)


let__13743 := tmp16455
_ = let__13743

tmp16489 := GConsP(__e, let__13743)

var ifres16456 Obj

if True == tmp16489 {
tmp16457 := GHd(__e, let__13743)

tmp16458 := Call2(__e, SymFn(symshen_4lazyderef), tmp16457, V5711)


let__13744 := tmp16458
_ = let__13744

tmp16488 := GEq(__e, let__13744, symwhere)

var ifres16459 Obj

if True == tmp16488 {
tmp16460 := GTl(__e, let__13743)

tmp16461 := Call2(__e, SymFn(symshen_4lazyderef), tmp16460, V5711)


let__13745 := tmp16461
_ = let__13745

tmp16487 := GConsP(__e, let__13745)

var ifres16462 Obj

if True == tmp16487 {
tmp16463 := GHd(__e, let__13745)

let__13746 := tmp16463
_ = let__13746

tmp16464 := GTl(__e, let__13745)

tmp16465 := Call2(__e, SymFn(symshen_4lazyderef), tmp16464, V5711)


let__13747 := tmp16465
_ = let__13747

tmp16486 := GConsP(__e, let__13747)

var ifres16466 Obj

if True == tmp16486 {
tmp16467 := GHd(__e, let__13747)

let__13748 := tmp16467
_ = let__13748

tmp16468 := GTl(__e, let__13747)

tmp16469 := Call2(__e, SymFn(symshen_4lazyderef), tmp16468, V5711)


let__13749 := tmp16469
_ = let__13749

tmp16485 := GEq(__e, let__13749, Nil)

var ifres16470 Obj

if True == tmp16485 {
tmp16471 := Call1(__e, SymFn(symshen_4newpv), V5711)


let__13750 := tmp16471
_ = let__13750

tmp16472 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16472

tmp16473 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16474 := Call1(__e, SymFn(symshen_4curry), let__13746)


tmp16475 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16476 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16477 := MakeNative0(func(__e *ControlFlow) Obj {
tmp16478 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp16479 := GCons(__e, symverified, Nil)

tmp16480 := GCons(__e, tmp16478, tmp16479)

tmp16481 := GCons(__e, let__13750, tmp16480)

tmp16482 := GCons(__e, tmp16481, V5710)

__e.TailApply(SymFn(symshen_4t_d_1correct), let__13748, V5709, tmp16482, V5711, V5712, let__13741, V5714)
return nil


panic("unreachable")
})

return TailCall4(__e, SymFn(symshen_4cut), V5711, V5712, let__13741, tmp16477)


panic("unreachable")
})

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13750, symboolean, V5710, V5711, V5712, let__13741, tmp16476)
return nil


panic("unreachable")
})

return TailCall6(__e, SymFn(symbind), let__13750, tmp16474, V5711, V5712, let__13741, tmp16475)


panic("unreachable")
})

tmp16483 := Call4(__e, SymFn(symshen_4cut), V5711, V5712, let__13741, tmp16473)


tmp16484 := Call2(__e, SymFn(symshen_4gc), V5711, tmp16483)


ifres16470 = tmp16484


} else {
ifres16470 = False


}

ifres16466 = ifres16470


} else {
ifres16466 = False


}

ifres16462 = ifres16466


} else {
ifres16462 = False


}

ifres16459 = ifres16462


} else {
ifres16459 = False


}

ifres16456 = ifres16459


} else {
ifres16456 = False


}

ifres16454 = ifres16456


} else {
ifres16454 = False


}

let__13742 := ifres16454
_ = let__13742

tmp16499 := GEq(__e, let__13742, False)

if True == tmp16499 {
tmp16495 := Call1(__e, SymFn(symshen_4unlocked_2), V5712)


var ifres16491 Obj

if True == tmp16495 {
tmp16492 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16492

tmp16493 := Call1(__e, SymFn(symshen_4curry), V5708)


tmp16494 := Call(__e, SymFn(symshen_4system_1S_1h), tmp16493, V5709, V5710, V5711, V5712, let__13741, V5714)


ifres16491 = tmp16494


} else {
ifres16491 = False


}

let__13751 := ifres16491
_ = let__13751

tmp16497 := GEq(__e, let__13751, False)

if True == tmp16497 {
return TailCall2(__e, SymFn(symshen_4unlock), V5712, let__13741)
} else {
return let__13751
}


} else {
return let__13742
}


panic("unreachable")
}())
}, 7)

tmp16500 := Call2(__e, ns2_1set, symshen_4t_d_1correct, tmp16452)


_ = tmp16500

tmp16501 := MakeNative(func(__e *ControlFlow) {
V5726 := __e.Get(1)
V5727 := __e.Get(2)
V5728 := __e.Get(3)
V5729 := __e.Get(4)
V5730 := __e.Get(5)
V5731 := __e.Get(6)
V5732 := __e.Get(7)
V5733 := __e.Get(8)
__e.ReturnDirect(func() Obj {
tmp16508 := Call1(__e, SymFn(symshen_4unlocked_2), V5731)


var ifres16502 Obj

if True == tmp16508 {
tmp16503 := Call2(__e, SymFn(symshen_4lazyderef), V5726, V5730)


let__13753 := tmp16503
_ = let__13753

tmp16507 := GEq(__e, let__13753, Nil)

var ifres16504 Obj

if True == tmp16507 {
tmp16505 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16505

tmp16506 := Call6(__e, SymFn(symis_b), V5727, V5729, V5730, V5731, V5732, V5733)


ifres16504 = tmp16506


} else {
ifres16504 = False


}

ifres16502 = ifres16504


} else {
ifres16502 = False


}

let__13752 := ifres16502
_ = let__13752

tmp16540 := GEq(__e, let__13752, False)

if True == tmp16540 {
tmp16538 := Call1(__e, SymFn(symshen_4unlocked_2), V5731)


if True == tmp16538 {
tmp16509 := Call2(__e, SymFn(symshen_4lazyderef), V5726, V5730)


let__13754 := tmp16509
_ = let__13754

tmp16536 := GConsP(__e, let__13754)

if True == tmp16536 {
tmp16510 := GHd(__e, let__13754)

let__13755 := tmp16510
_ = let__13755

tmp16511 := GTl(__e, let__13754)

let__13756 := tmp16511
_ = let__13756

tmp16512 := Call2(__e, SymFn(symshen_4lazyderef), V5727, V5730)


let__13757 := tmp16512
_ = let__13757

tmp16534 := GConsP(__e, let__13757)

if True == tmp16534 {
tmp16513 := GHd(__e, let__13757)

let__13758 := tmp16513
_ = let__13758

tmp16514 := GTl(__e, let__13757)

tmp16515 := Call2(__e, SymFn(symshen_4lazyderef), tmp16514, V5730)


let__13759 := tmp16515
_ = let__13759

tmp16532 := GConsP(__e, let__13759)

if True == tmp16532 {
tmp16516 := GHd(__e, let__13759)

tmp16517 := Call2(__e, SymFn(symshen_4lazyderef), tmp16516, V5730)


let__13760 := tmp16517
_ = let__13760

tmp16530 := GEq(__e, let__13760, sym_1_1_6)

if True == tmp16530 {
tmp16518 := GTl(__e, let__13759)

tmp16519 := Call2(__e, SymFn(symshen_4lazyderef), tmp16518, V5730)


let__13761 := tmp16519
_ = let__13761

tmp16528 := GConsP(__e, let__13761)

if True == tmp16528 {
tmp16520 := GHd(__e, let__13761)

let__13762 := tmp16520
_ = let__13762

tmp16521 := GTl(__e, let__13761)

tmp16522 := Call2(__e, SymFn(symshen_4lazyderef), tmp16521, V5730)


let__13763 := tmp16522
_ = let__13763

tmp16526 := GEq(__e, let__13763, Nil)

if True == tmp16526 {
tmp16523 := Call0(__e, SymFn(symshen_4incinfs))


_ = tmp16523

tmp16524 := MakeNative0(func(__e *ControlFlow) Obj {
__e.TailApply(SymFn(symshen_4t_d_1integrity), let__13756, let__13762, V5728, V5729, V5730, V5731, V5732, V5733)
return nil
panic("unreachable")
})

__e.TailApply(SymFn(symshen_4system_1S_1h), let__13755, let__13758, V5728, V5730, V5731, V5732, tmp16524)
return nil


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return False
}


} else {
return let__13752
}


panic("unreachable")
}())
}, 8)

tmp16541 := Call2(__e, ns2_1set, symshen_4t_d_1integrity, tmp16501)


_ = tmp16541

tmp16542 := MakeNative1(func(__e *ControlFlow, V5746 Obj) Obj {
tmp16548 := GVectorP(__e, V5746)

if True == tmp16548 {
tmp16545 := PrimGuard1(__e, symstring_2, PrimIsString, V5746)

if True == GNot(__e, tmp16545) {
tmp16543 := GVecGet(__e, V5746, MakeInteger(0))

return GEq(__e, tmp16543, symshen_4print_1freshterm)


} else {
return False
}


} else {
return False
}


panic("unreachable")
})

return TailCall2(__e, ns2_1set, symshen_4freshterm_2, tmp16542)




panic("unreachable")
})

