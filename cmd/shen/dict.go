//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var DictMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp17916 := MakeNative1(func(__e *ControlFlow, V4222 Obj) Obj {
if True == GLt(__e, V4222, MakeInteger(1)) {
tmp17917 := Call3(__e, SymFn(symshen_4app), V4222, MakeString(""), symshen_4s)


return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("invalid initial dict size: "), tmp17917))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("invalid initial dict size: "), tmp17917)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()


} else {
tmp17920 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symabsvector) {
return PrimAbsvector(GAdd(__e, MakeInteger(3), V4222))
}
__typedArg0 := GAdd(__e, MakeInteger(3), V4222)
return Call1(__e, SymFn(symabsvector), __typedArg0)
})()

let__17892 := tmp17920
_ = let__17892

tmp17921 := GVecSet(__e, let__17892, MakeInteger(0), symshen_4dictionary)

let__17893 := tmp17921
_ = let__17893

tmp17922 := GVecSet(__e, let__17892, MakeInteger(1), V4222)

let__17894 := tmp17922
_ = let__17894

tmp17923 := GVecSet(__e, let__17892, MakeInteger(2), MakeInteger(0))

let__17895 := tmp17923
_ = let__17895

tmp17925 := Call4(__e, SymFn(symshen_4fillvector), let__17892, MakeInteger(3), GAdd(__e, MakeInteger(2), V4222), Nil)


let__17896 := tmp17925
_ = let__17896

return let__17892


}


panic("unreachable")
})

tmp17928 := Call2(__e, ns2_1set, symshen_4dict, tmp17916)


_ = tmp17928

tmp17929 := MakeNative1(func(__e *ControlFlow, V4228 Obj) Obj {
tmp17934 := GVectorP(__e, V4228)

if True == tmp17934 {
tmp17930 := MakeNative0(func(__e *ControlFlow) Obj {
return GVecGet(__e, V4228, MakeInteger(0))
panic("unreachable")
})

tmp17931 := MakeNative1(func(__e *ControlFlow, Z4229 Obj) Obj {
return symshen_4not_1dictionary
panic("unreachable")
})

tmp17932 := Call2(__e, try_1catch, tmp17930, tmp17931)


return GEq(__e, tmp17932, symshen_4dictionary)


} else {
return False
}


panic("unreachable")
})

tmp17935 := Call2(__e, ns2_1set, symshen_4dict_2, tmp17929)


_ = tmp17935

tmp17936 := MakeNative1(func(__e *ControlFlow, V4230 Obj) Obj {
return GVecGet(__e, V4230, MakeInteger(1))
panic("unreachable")
})

tmp17937 := Call2(__e, ns2_1set, symshen_4dict_1capacity, tmp17936)


_ = tmp17937

tmp17938 := MakeNative1(func(__e *ControlFlow, V4231 Obj) Obj {
return GVecGet(__e, V4231, MakeInteger(2))
panic("unreachable")
})

tmp17939 := Call2(__e, ns2_1set, symshen_4dict_1count, tmp17938)


_ = tmp17939

tmp17940 := MakeNative2(func(__e *ControlFlow, V4232, V4233 Obj) Obj {
return GVecSet(__e, V4232, MakeInteger(2), V4233)
panic("unreachable")
})

tmp17941 := Call2(__e, ns2_1set, symshen_4dict_1count_1_6, tmp17940)


_ = tmp17941

tmp17942 := MakeNative2(func(__e *ControlFlow, V4234, V4235 Obj) Obj {
return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(sym_5_1address) {
return PrimVectorGet(V4234, GAdd(__e, MakeInteger(3), V4235))
}
__typedArg0 := V4234
__typedArg1 := GAdd(__e, MakeInteger(3), V4235)
return Call2(__e, SymFn(sym_5_1address), __typedArg0, __typedArg1)
})()


panic("unreachable")
})

tmp17944 := Call2(__e, ns2_1set, symshen_4_5_1dict_1bucket, tmp17942)


_ = tmp17944

tmp17945 := MakeNative3(func(__e *ControlFlow, V4236, V4237, V4238 Obj) Obj {
return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symaddress_1_6) {
return PrimVectorSet(V4236, GAdd(__e, MakeInteger(3), V4237), V4238)
}
__typedArg0 := V4236
__typedArg1 := GAdd(__e, MakeInteger(3), V4237)
__typedArg2 := V4238
return Call3(__e, SymFn(symaddress_1_6), __typedArg0, __typedArg1, __typedArg2)
})()


panic("unreachable")
})

tmp17947 := Call2(__e, ns2_1set, symshen_4dict_1bucket_1_6, tmp17945)


_ = tmp17947

tmp17948 := MakeNative3(func(__e *ControlFlow, V4239, V4240, V4241 Obj) Obj {
tmp17949 := Call1(__e, SymFn(symlength), V4241)


tmp17950 := Call1(__e, SymFn(symlength), V4240)


let__17897 := GSub(__e, tmp17949, tmp17950)
_ = let__17897

tmp17952 := Call1(__e, SymFn(symshen_4dict_1count), V4239)


return TailCall2(__e, SymFn(symshen_4dict_1count_1_6), V4239, GAdd(__e, let__17897, tmp17952))


panic("unreachable")
})

tmp17954 := Call2(__e, ns2_1set, symshen_4dict_1update_1count, tmp17948)


_ = tmp17954

tmp17955 := MakeNative2(func(__e *ControlFlow, V4243, V4244 Obj) Obj {
tmp17956 := Call1(__e, SymFn(symshen_4dict_1capacity), V4243)


let__17898 := tmp17956
_ = let__17898

tmp17958 := Call2(__e, SymFn(symhash), V4244, GAdd(__e, MakeInteger(1), let__17898))


let__17899 := tmp17958
_ = let__17899

tmp17962 := GGt(__e, let__17899, MakeInteger(0))

var ifres17960 Obj

if True == tmp17962 {
ifres17960 = GLe(__e, let__17899, let__17898)


} else {
ifres17960 = False


}

if True == ifres17960 {
return GSub(__e, let__17899, MakeInteger(1))
} else {
return MakeInteger(0)
}


panic("unreachable")
})

tmp17963 := Call2(__e, ns2_1set, symshen_4dict_1index, tmp17955)


_ = tmp17963

tmp17964 := MakeNative3(func(__e *ControlFlow, V4247, V4248, V4249 Obj) Obj {
tmp17965 := Call2(__e, SymFn(symshen_4dict_1index), V4247, V4248)


let__17900 := tmp17965
_ = let__17900

tmp17966 := Call2(__e, SymFn(symshen_4_5_1dict_1bucket), V4247, let__17900)


let__17901 := tmp17966
_ = let__17901

tmp17967 := Call3(__e, SymFn(symshen_4assoc_1set), V4248, V4249, let__17901)


let__17902 := tmp17967
_ = let__17902

tmp17968 := Call3(__e, SymFn(symshen_4dict_1bucket_1_6), V4247, let__17900, let__17902)


let__17903 := tmp17968
_ = let__17903

tmp17969 := Call3(__e, SymFn(symshen_4dict_1update_1count), V4247, let__17901, let__17902)


let__17904 := tmp17969
_ = let__17904

return V4249


panic("unreachable")
})

tmp17970 := Call2(__e, ns2_1set, symshen_4dict_1_6, tmp17964)


_ = tmp17970

tmp17971 := MakeNative2(func(__e *ControlFlow, V4255, V4256 Obj) Obj {
tmp17972 := Call2(__e, SymFn(symshen_4dict_1index), V4255, V4256)


let__17905 := tmp17972
_ = let__17905

tmp17973 := Call2(__e, SymFn(symshen_4_5_1dict_1bucket), V4255, let__17905)


let__17906 := tmp17973
_ = let__17906

tmp17974 := Call2(__e, SymFn(symassoc), V4256, let__17906)


let__17907 := tmp17974
_ = let__17907

tmp17978 := Call1(__e, SymFn(symempty_2), let__17907)


if True == tmp17978 {
tmp17975 := Call3(__e, SymFn(symshen_4app), V4256, MakeString(" not found in dict\n"), symshen_4a)


return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("value "), tmp17975))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("value "), tmp17975)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()


} else {
return GTl(__e, let__17907)
}


panic("unreachable")
})

tmp17979 := Call2(__e, ns2_1set, symshen_4_5_1dict, tmp17971)


_ = tmp17979

tmp17980 := MakeNative2(func(__e *ControlFlow, V4260, V4261 Obj) Obj {
tmp17981 := Call2(__e, SymFn(symshen_4dict_1index), V4260, V4261)


let__17908 := tmp17981
_ = let__17908

tmp17982 := Call2(__e, SymFn(symshen_4_5_1dict_1bucket), V4260, let__17908)


let__17909 := tmp17982
_ = let__17909

tmp17983 := Call2(__e, SymFn(symshen_4assoc_1rm), V4261, let__17909)


let__17910 := tmp17983
_ = let__17910

tmp17984 := Call3(__e, SymFn(symshen_4dict_1bucket_1_6), V4260, let__17908, let__17910)


let__17911 := tmp17984
_ = let__17911

tmp17985 := Call3(__e, SymFn(symshen_4dict_1update_1count), V4260, let__17909, let__17910)


let__17912 := tmp17985
_ = let__17912

return V4261


panic("unreachable")
})

tmp17986 := Call2(__e, ns2_1set, symshen_4dict_1rm, tmp17980)


_ = tmp17986

tmp17987 := MakeNative3(func(__e *ControlFlow, V4267, V4268, V4269 Obj) Obj {
tmp17988 := Call1(__e, SymFn(symshen_4dict_1capacity), V4268)


let__17913 := tmp17988
_ = let__17913

return TailCall5(__e, SymFn(symshen_4dict_1fold_1h), V4267, V4268, V4269, MakeInteger(0), let__17913)


panic("unreachable")
})

tmp17989 := Call2(__e, ns2_1set, symshen_4dict_1fold, tmp17987)


_ = tmp17989

tmp17990 := (func() Obj {
var __self Obj
__self = MakeNative5(func(__e *ControlFlow, __self1, __self2, __self3, __self4, __self5 Obj) Obj {
__selftop:
V4272 := __self1
_ = V4272
V4273 := __self2
_ = V4273
V4274 := __self3
_ = V4274
V4275 := __self4
_ = V4275
V4276 := __self5
_ = V4276
tmp17995 := GEq(__e, V4275, V4276)

if True == tmp17995 {
return V4274
} else {
tmp17991 := Call2(__e, SymFn(symshen_4_5_1dict_1bucket), V4273, V4275)


let__17914 := tmp17991
_ = let__17914

tmp17992 := Call3(__e, SymFn(symshen_4bucket_1fold), V4272, let__17914, V4274)


let__17915 := tmp17992
_ = let__17915

if SymFn(symshen_4dict_1fold_1h) == __self {
__self1, __self2, __self3, __self4, __self5 = V4272, V4273, let__17915, GAdd(__e, MakeInteger(1), V4275), V4276
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4dict_1fold_1h), V4272, V4273, let__17915, GAdd(__e, MakeInteger(1), V4275), V4276)


}


panic("unreachable")
})
return __self
})()

tmp17996 := Call2(__e, ns2_1set, symshen_4dict_1fold_1h, tmp17990)


_ = tmp17996

tmp17997 := MakeNative3(func(__e *ControlFlow, V4279, V4280, V4281 Obj) Obj {
tmp18012 := GEq(__e, Nil, V4280)

if True == tmp18012 {
return V4281
} else {
tmp18010 := GConsP(__e, V4280)

var ifres18007 Obj

if True == tmp18010 {
tmp18008 := GHd(__e, V4280)

tmp18009 := GConsP(__e, tmp18008)

ifres18007 = tmp18009


} else {
ifres18007 = False


}

if True == ifres18007 {
tmp17998 := GHd(__e, V4280)

tmp17999 := GHd(__e, tmp17998)

tmp18000 := Call1(__e, V4279, tmp17999)


tmp18001 := GHd(__e, V4280)

tmp18002 := GTl(__e, tmp18001)

tmp18003 := Call1(__e, tmp18000, tmp18002)


tmp18004 := GTl(__e, V4280)

tmp18005 := Call3(__e, SymFn(symshen_4bucket_1fold), V4279, tmp18004, V4281)


return TailCall1(__e, tmp18003, tmp18005)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4bucket_1fold)
}


}


panic("unreachable")
})

tmp18013 := Call2(__e, ns2_1set, symshen_4bucket_1fold, tmp17997)


_ = tmp18013

tmp18014 := MakeNative1(func(__e *ControlFlow, V4282 Obj) Obj {
tmp18015 := MakeNative1(func(__e *ControlFlow, Z4283 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z4284 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z4285 Obj) Obj {
return GCons(__e, Z4283, Z4285)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

return TailCall3(__e, SymFn(symshen_4dict_1fold), tmp18015, V4282, Nil)


panic("unreachable")
})

tmp18016 := Call2(__e, ns2_1set, symshen_4dict_1keys, tmp18014)


_ = tmp18016

tmp18017 := MakeNative1(func(__e *ControlFlow, V4286 Obj) Obj {
tmp18018 := MakeNative1(func(__e *ControlFlow, Z4287 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z4288 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Z4289 Obj) Obj {
return GCons(__e, Z4288, Z4289)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

return TailCall3(__e, SymFn(symshen_4dict_1fold), tmp18018, V4286, Nil)


panic("unreachable")
})

return TailCall2(__e, ns2_1set, symshen_4dict_1values, tmp18017)




panic("unreachable")
})

