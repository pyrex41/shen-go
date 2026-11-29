//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var LoadMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp8953 := MakeNative1(func(__e *ControlFlow, V1262 Obj) Obj {
tmp8954 := GValue(__e, symshen_4_dtc_d)

let__8935 := tmp8954
_ = let__8935

tmp8955 := PrimGuard1(__e, symget_1time, PrimGetTime, symrun)

let__8937 := tmp8955
_ = let__8937

tmp8956 := Call1(__e, SymFn(symread_1file), V1262)


tmp8957 := Call2(__e, SymFn(symshen_4load_1help), let__8935, tmp8956)


let__8938 := tmp8957
_ = let__8938

tmp8958 := PrimGuard1(__e, symget_1time, PrimGetTime, symrun)

let__8939 := tmp8958
_ = let__8939

let__8940 := GSub(__e, let__8939, let__8937)
_ = let__8940

tmp8960 := PrimGuard1(__e, symstr, PrimStr, let__8940)

tmp8962 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcn) {
__typedS0, __typedOK0 := TypedString(MakeString("\nrun time: "))
__typedS1, __typedOK1 := TypedString(tmp8960)
__typedS2, __typedOK2 := TypedString(MakeString(" secs\n"))
if __typedOK0 && __typedOK1 && __typedOK2 && HasCanonicalPrimitiveBinding(symcn) {
return TypedMaterializeString((__typedS0 + (__typedS1 + __typedS2)))
}}
__typedArg0 := MakeString("\nrun time: ")
__typedArg1 := PrimGuard2(__e, symcn, PrimStringConcat, tmp8960, MakeString(" secs\n"))
return Call2(__e, SymFn(symcn), __typedArg0, __typedArg1)
})()

tmp8963 := Call0(__e, SymFn(symstoutput))


tmp8964 := Call2(__e, SymFn(sympr), tmp8962, tmp8963)


let__8941 := tmp8964
_ = let__8941

let__8936 := let__8938
_ = let__8936

var ifres8965 Obj

if True == let__8935 {
tmp8966 := Call0(__e, SymFn(syminferences))


tmp8967 := Call3(__e, SymFn(symshen_4app), tmp8966, MakeString(" inferences\n"), symshen_4a)


tmp8968 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("\ntypechecked in "), tmp8967)

tmp8969 := Call0(__e, SymFn(symstoutput))


tmp8970 := Call2(__e, SymFn(sympr), tmp8968, tmp8969)


ifres8965 = tmp8970


} else {
ifres8965 = symshen_4skip


}

let__8942 := ifres8965
_ = let__8942

return symloaded


panic("unreachable")
})

tmp8971 := Call2(__e, ns2_1set, symload, tmp8953)


_ = tmp8971

tmp8972 := MakeNative2(func(__e *ControlFlow, V1273, V1274 Obj) Obj {
tmp8974 := GEq(__e, False, V1273)

if True == tmp8974 {
return TailCall1(__e, SymFn(symshen_4eval_1and_1print), V1274)
} else {
return TailCall1(__e, SymFn(symshen_4check_1eval_1and_1print), V1274)
}


panic("unreachable")
})

tmp8975 := Call2(__e, ns2_1set, symshen_4load_1help, tmp8972)


_ = tmp8975

tmp8976 := MakeNative1(func(__e *ControlFlow, V1275 Obj) Obj {
tmp8977 := MakeNative1(func(__e *ControlFlow, Z1276 Obj) Obj {
tmp8978 := Call1(__e, SymFn(symshen_4shen_1_6kl), Z1276)


tmp8979 := Call1(__e, SymFn(symeval_1kl), tmp8978)


tmp8980 := Call3(__e, SymFn(symshen_4app), tmp8979, MakeString("\n"), symshen_4s)


tmp8981 := Call0(__e, SymFn(symstoutput))


return TailCall2(__e, SymFn(sympr), tmp8980, tmp8981)


panic("unreachable")
})

return TailCall2(__e, SymFn(symshen_4for_1each), tmp8977, V1275)


panic("unreachable")
})

tmp8982 := Call2(__e, ns2_1set, symshen_4eval_1and_1print, tmp8976)


_ = tmp8982

tmp8983 := MakeNative1(func(__e *ControlFlow, V1277 Obj) Obj {
tmp8984 := MakeNative1(func(__e *ControlFlow, Z1279 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4typetable), Z1279)
panic("unreachable")
})

tmp8985 := Call2(__e, SymFn(symmapcan), tmp8984, V1277)


let__8943 := tmp8985
_ = let__8943

tmp8986 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, SymFn(symshen_4assumetypes), let__8943)
panic("unreachable")
})

tmp8987 := MakeNative1(func(__e *ControlFlow, Z1281 Obj) Obj {
return TailCall2(__e, SymFn(symshen_4unwind_1types), Z1281, let__8943)
panic("unreachable")
})

tmp8988 := Call2(__e, try_1catch, tmp8986, tmp8987)


let__8944 := tmp8988
_ = let__8944

tmp8989 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, SymFn(symshen_4work_1through), V1277)
panic("unreachable")
})

tmp8990 := MakeNative1(func(__e *ControlFlow, Z1282 Obj) Obj {
return TailCall2(__e, SymFn(symshen_4unwind_1types), Z1282, let__8943)
panic("unreachable")
})

return TailCall2(__e, try_1catch, tmp8989, tmp8990)


panic("unreachable")
})

tmp8991 := Call2(__e, ns2_1set, symshen_4check_1eval_1and_1print, tmp8983)


_ = tmp8991

tmp8992 := MakeNative1(func(__e *ControlFlow, V1287 Obj) Obj {
tmp9031 := GConsP(__e, V1287)

var ifres9016 Obj

if True == tmp9031 {
tmp9029 := GHd(__e, V1287)

tmp9030 := GEq(__e, symdefine, tmp9029)

var ifres9017 Obj

if True == tmp9030 {
tmp9027 := GTl(__e, V1287)

tmp9028 := GConsP(__e, tmp9027)

var ifres9018 Obj

if True == tmp9028 {
tmp9024 := GTl(__e, V1287)

tmp9025 := GTl(__e, tmp9024)

tmp9026 := GConsP(__e, tmp9025)

var ifres9019 Obj

if True == tmp9026 {
tmp9020 := GTl(__e, V1287)

tmp9021 := GTl(__e, tmp9020)

tmp9022 := GHd(__e, tmp9021)

tmp9023 := GEq(__e, sym_i, tmp9022)

ifres9019 = tmp9023


} else {
ifres9019 = False


}

ifres9018 = ifres9019


} else {
ifres9018 = False


}

ifres9017 = ifres9018


} else {
ifres9017 = False


}

ifres9016 = ifres9017


} else {
ifres9016 = False


}

if True == ifres9016 {
tmp8993 := GTl(__e, V1287)

tmp8994 := GHd(__e, tmp8993)

tmp8995 := GTl(__e, V1287)

tmp8996 := GHd(__e, tmp8995)

tmp8997 := GTl(__e, V1287)

tmp8998 := GTl(__e, tmp8997)

tmp8999 := GTl(__e, tmp8998)

tmp9000 := Call2(__e, SymFn(symshen_4type_1F), tmp8996, tmp8999)


tmp9001 := Call1(__e, SymFn(symshen_4rectify_1type), tmp9000)


tmp9002 := GCons(__e, tmp9001, Nil)

return GCons(__e, tmp8994, tmp9002)


} else {
tmp9014 := GConsP(__e, V1287)

var ifres9008 Obj

if True == tmp9014 {
tmp9012 := GHd(__e, V1287)

tmp9013 := GEq(__e, symdefine, tmp9012)

var ifres9009 Obj

if True == tmp9013 {
tmp9010 := GTl(__e, V1287)

tmp9011 := GConsP(__e, tmp9010)

ifres9009 = tmp9011


} else {
ifres9009 = False


}

ifres9008 = ifres9009


} else {
ifres9008 = False


}

if True == ifres9008 {
tmp9003 := GTl(__e, V1287)

tmp9004 := GHd(__e, tmp9003)

tmp9005 := Call3(__e, SymFn(symshen_4app), tmp9004, MakeString("\n"), symshen_4a)


return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("missing { in "), tmp9005))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("missing { in "), tmp9005)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()


} else {
return Nil
}


}


panic("unreachable")
})

tmp9032 := Call2(__e, ns2_1set, symshen_4typetable, tmp8992)


_ = tmp9032

tmp9033 := MakeNative2(func(__e *ControlFlow, V1294, V1295 Obj) Obj {
tmp9045 := GConsP(__e, V1295)

var ifres9042 Obj

if True == tmp9045 {
tmp9043 := GHd(__e, V1295)

tmp9044 := GEq(__e, sym_j, tmp9043)

ifres9042 = tmp9044


} else {
ifres9042 = False


}

if True == ifres9042 {
return Nil
} else {
tmp9040 := GConsP(__e, V1295)

if True == tmp9040 {
tmp9034 := GHd(__e, V1295)

tmp9035 := GTl(__e, V1295)

tmp9036 := Call2(__e, SymFn(symshen_4type_1F), V1294, tmp9035)


return GCons(__e, tmp9034, tmp9036)


} else {
tmp9037 := Call3(__e, SymFn(symshen_4app), V1294, MakeString("\n"), symshen_4a)


return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("missing } in "), tmp9037))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("missing } in "), tmp9037)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()


}


}


panic("unreachable")
})

tmp9046 := Call2(__e, ns2_1set, symshen_4type_1F, tmp9033)


_ = tmp9046

tmp9047 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V1298 := __self1
_ = V1298
tmp9060 := GEq(__e, Nil, V1298)

if True == tmp9060 {
return Nil
} else {
tmp9058 := GConsP(__e, V1298)

var ifres9055 Obj

if True == tmp9058 {
tmp9056 := GTl(__e, V1298)

tmp9057 := GConsP(__e, tmp9056)

ifres9055 = tmp9057


} else {
ifres9055 = False


}

if True == ifres9055 {
tmp9048 := GHd(__e, V1298)

tmp9049 := GTl(__e, V1298)

tmp9050 := GHd(__e, tmp9049)

tmp9051 := Call2(__e, SymFn(symdeclare), tmp9048, tmp9050)


_ = tmp9051

tmp9052 := GTl(__e, V1298)

tmp9053 := GTl(__e, tmp9052)

if SymFn(symshen_4assumetypes) == __self {
__self1 = tmp9053
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4assumetypes), tmp9053)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.assumetype"))
}


}


panic("unreachable")
})
return __self
})()

tmp9061 := Call2(__e, ns2_1set, symshen_4assumetypes, tmp9047)


_ = tmp9061

tmp9062 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V1303 := __self1
_ = V1303
V1304 := __self2
_ = V1304
tmp9072 := GConsP(__e, V1304)

var ifres9069 Obj

if True == tmp9072 {
tmp9070 := GTl(__e, V1304)

tmp9071 := GConsP(__e, tmp9070)

ifres9069 = tmp9071


} else {
ifres9069 = False


}

if True == ifres9069 {
tmp9063 := GHd(__e, V1304)

tmp9064 := Call1(__e, SymFn(symdestroy), tmp9063)


_ = tmp9064

tmp9065 := GTl(__e, V1304)

tmp9066 := GTl(__e, tmp9065)

if SymFn(symshen_4unwind_1types) == __self {
__self1, __self2 = V1303, tmp9066
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4unwind_1types), V1303, tmp9066)


} else {
tmp9067 := PrimGuard1(__e, symerror_1to_1string, PrimErrorToString, V1303)

return PrimGuard1(__e, symsimple_1error, PrimSimpleError, tmp9067)


}


panic("unreachable")
})
return __self
})()

tmp9073 := Call2(__e, ns2_1set, symshen_4unwind_1types, tmp9062)


_ = tmp9073

tmp9074 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V1307 := __self1
_ = V1307
tmp9117 := GEq(__e, Nil, V1307)

if True == tmp9117 {
return Nil
} else {
tmp9115 := GConsP(__e, V1307)

var ifres9103 Obj

if True == tmp9115 {
tmp9113 := GTl(__e, V1307)

tmp9114 := GConsP(__e, tmp9113)

var ifres9104 Obj

if True == tmp9114 {
tmp9110 := GTl(__e, V1307)

tmp9111 := GTl(__e, tmp9110)

tmp9112 := GConsP(__e, tmp9111)

var ifres9105 Obj

if True == tmp9112 {
tmp9106 := GTl(__e, V1307)

tmp9107 := GHd(__e, tmp9106)

tmp9108 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp9109 := GEq(__e, tmp9107, tmp9108)

ifres9105 = tmp9109


} else {
ifres9105 = False


}

ifres9104 = ifres9105


} else {
ifres9104 = False


}

ifres9103 = ifres9104


} else {
ifres9103 = False


}

if True == ifres9103 {
tmp9075 := GHd(__e, V1307)

tmp9076 := GTl(__e, V1307)

tmp9077 := GTl(__e, tmp9076)

tmp9078 := GHd(__e, tmp9077)

tmp9079 := Call2(__e, SymFn(symshen_4typecheck), tmp9075, tmp9078)


let__8945 := tmp9079
_ = let__8945

tmp9093 := GEq(__e, let__8945, False)

if True == tmp9093 {
return TailCall0(__e, SymFn(symshen_4type_1error))
} else {
tmp9080 := GHd(__e, V1307)

tmp9081 := Call1(__e, SymFn(symshen_4shen_1_6kl), tmp9080)


tmp9082 := Call1(__e, SymFn(symeval_1kl), tmp9081)


let__8946 := tmp9082
_ = let__8946

tmp9083 := Call1(__e, SymFn(symshen_4pretty_1type), let__8945)


tmp9084 := Call3(__e, SymFn(symshen_4app), tmp9083, MakeString("\n"), symshen_4r)


tmp9086 := Call3(__e, SymFn(symshen_4app), let__8946, PrimGuard2(__e, symcn, PrimStringConcat, MakeString(" : "), tmp9084), symshen_4s)


tmp9087 := Call0(__e, SymFn(symstoutput))


tmp9088 := Call2(__e, SymFn(sympr), tmp9086, tmp9087)


let__8947 := tmp9088
_ = let__8947

tmp9089 := GTl(__e, V1307)

tmp9090 := GTl(__e, tmp9089)

tmp9091 := GTl(__e, tmp9090)

if SymFn(symshen_4work_1through) == __self {
__self1 = tmp9091
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4work_1through), tmp9091)


}


} else {
tmp9101 := GConsP(__e, V1307)

if True == tmp9101 {
tmp9094 := GHd(__e, V1307)

tmp9095 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp9096 := GTl(__e, V1307)

tmp9097 := GCons(__e, symA, tmp9096)

tmp9098 := GCons(__e, tmp9095, tmp9097)

tmp9099 := GCons(__e, tmp9094, tmp9098)

if SymFn(symshen_4work_1through) == __self {
__self1 = tmp9099
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4work_1through), tmp9099)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.work-through"))
}


}


}


panic("unreachable")
})
return __self
})()

tmp9118 := Call2(__e, ns2_1set, symshen_4work_1through, tmp9074)


_ = tmp9118

tmp9119 := MakeNative1(func(__e *ControlFlow, V1312 Obj) Obj {
tmp9243 := GConsP(__e, V1312)

var ifres9135 Obj

if True == tmp9243 {
tmp9241 := GHd(__e, V1312)

tmp9242 := GConsP(__e, tmp9241)

var ifres9136 Obj

if True == tmp9242 {
tmp9238 := GHd(__e, V1312)

tmp9239 := GHd(__e, tmp9238)

tmp9240 := GEq(__e, symlist, tmp9239)

var ifres9137 Obj

if True == tmp9240 {
tmp9235 := GHd(__e, V1312)

tmp9236 := GTl(__e, tmp9235)

tmp9237 := GConsP(__e, tmp9236)

var ifres9138 Obj

if True == tmp9237 {
tmp9231 := GHd(__e, V1312)

tmp9232 := GTl(__e, tmp9231)

tmp9233 := GTl(__e, tmp9232)

tmp9234 := GEq(__e, Nil, tmp9233)

var ifres9139 Obj

if True == tmp9234 {
tmp9229 := GTl(__e, V1312)

tmp9230 := GConsP(__e, tmp9229)

var ifres9140 Obj

if True == tmp9230 {
tmp9226 := GTl(__e, V1312)

tmp9227 := GHd(__e, tmp9226)

tmp9228 := GEq(__e, sym_1_1_6, tmp9227)

var ifres9141 Obj

if True == tmp9228 {
tmp9223 := GTl(__e, V1312)

tmp9224 := GTl(__e, tmp9223)

tmp9225 := GConsP(__e, tmp9224)

var ifres9142 Obj

if True == tmp9225 {
tmp9219 := GTl(__e, V1312)

tmp9220 := GTl(__e, tmp9219)

tmp9221 := GHd(__e, tmp9220)

tmp9222 := GConsP(__e, tmp9221)

var ifres9143 Obj

if True == tmp9222 {
tmp9214 := GTl(__e, V1312)

tmp9215 := GTl(__e, tmp9214)

tmp9216 := GHd(__e, tmp9215)

tmp9217 := GHd(__e, tmp9216)

tmp9218 := GEq(__e, symstr, tmp9217)

var ifres9144 Obj

if True == tmp9218 {
tmp9209 := GTl(__e, V1312)

tmp9210 := GTl(__e, tmp9209)

tmp9211 := GHd(__e, tmp9210)

tmp9212 := GTl(__e, tmp9211)

tmp9213 := GConsP(__e, tmp9212)

var ifres9145 Obj

if True == tmp9213 {
tmp9203 := GTl(__e, V1312)

tmp9204 := GTl(__e, tmp9203)

tmp9205 := GHd(__e, tmp9204)

tmp9206 := GTl(__e, tmp9205)

tmp9207 := GHd(__e, tmp9206)

tmp9208 := GConsP(__e, tmp9207)

var ifres9146 Obj

if True == tmp9208 {
tmp9196 := GTl(__e, V1312)

tmp9197 := GTl(__e, tmp9196)

tmp9198 := GHd(__e, tmp9197)

tmp9199 := GTl(__e, tmp9198)

tmp9200 := GHd(__e, tmp9199)

tmp9201 := GHd(__e, tmp9200)

tmp9202 := GEq(__e, symlist, tmp9201)

var ifres9147 Obj

if True == tmp9202 {
tmp9189 := GTl(__e, V1312)

tmp9190 := GTl(__e, tmp9189)

tmp9191 := GHd(__e, tmp9190)

tmp9192 := GTl(__e, tmp9191)

tmp9193 := GHd(__e, tmp9192)

tmp9194 := GTl(__e, tmp9193)

tmp9195 := GConsP(__e, tmp9194)

var ifres9148 Obj

if True == tmp9195 {
tmp9181 := GTl(__e, V1312)

tmp9182 := GTl(__e, tmp9181)

tmp9183 := GHd(__e, tmp9182)

tmp9184 := GTl(__e, tmp9183)

tmp9185 := GHd(__e, tmp9184)

tmp9186 := GTl(__e, tmp9185)

tmp9187 := GTl(__e, tmp9186)

tmp9188 := GEq(__e, Nil, tmp9187)

var ifres9149 Obj

if True == tmp9188 {
tmp9175 := GTl(__e, V1312)

tmp9176 := GTl(__e, tmp9175)

tmp9177 := GHd(__e, tmp9176)

tmp9178 := GTl(__e, tmp9177)

tmp9179 := GTl(__e, tmp9178)

tmp9180 := GConsP(__e, tmp9179)

var ifres9150 Obj

if True == tmp9180 {
tmp9168 := GTl(__e, V1312)

tmp9169 := GTl(__e, tmp9168)

tmp9170 := GHd(__e, tmp9169)

tmp9171 := GTl(__e, tmp9170)

tmp9172 := GTl(__e, tmp9171)

tmp9173 := GTl(__e, tmp9172)

tmp9174 := GEq(__e, Nil, tmp9173)

var ifres9151 Obj

if True == tmp9174 {
tmp9164 := GTl(__e, V1312)

tmp9165 := GTl(__e, tmp9164)

tmp9166 := GTl(__e, tmp9165)

tmp9167 := GEq(__e, Nil, tmp9166)

var ifres9152 Obj

if True == tmp9167 {
tmp9153 := GHd(__e, V1312)

tmp9154 := GTl(__e, tmp9153)

tmp9155 := GHd(__e, tmp9154)

tmp9156 := GTl(__e, V1312)

tmp9157 := GTl(__e, tmp9156)

tmp9158 := GHd(__e, tmp9157)

tmp9159 := GTl(__e, tmp9158)

tmp9160 := GHd(__e, tmp9159)

tmp9161 := GTl(__e, tmp9160)

tmp9162 := GHd(__e, tmp9161)

tmp9163 := GEq(__e, tmp9155, tmp9162)

ifres9152 = tmp9163


} else {
ifres9152 = False


}

ifres9151 = ifres9152


} else {
ifres9151 = False


}

ifres9150 = ifres9151


} else {
ifres9150 = False


}

ifres9149 = ifres9150


} else {
ifres9149 = False


}

ifres9148 = ifres9149


} else {
ifres9148 = False


}

ifres9147 = ifres9148


} else {
ifres9147 = False


}

ifres9146 = ifres9147


} else {
ifres9146 = False


}

ifres9145 = ifres9146


} else {
ifres9145 = False


}

ifres9144 = ifres9145


} else {
ifres9144 = False


}

ifres9143 = ifres9144


} else {
ifres9143 = False


}

ifres9142 = ifres9143


} else {
ifres9142 = False


}

ifres9141 = ifres9142


} else {
ifres9141 = False


}

ifres9140 = ifres9141


} else {
ifres9140 = False


}

ifres9139 = ifres9140


} else {
ifres9139 = False


}

ifres9138 = ifres9139


} else {
ifres9138 = False


}

ifres9137 = ifres9138


} else {
ifres9137 = False


}

ifres9136 = ifres9137


} else {
ifres9136 = False


}

ifres9135 = ifres9136


} else {
ifres9135 = False


}

if True == ifres9135 {
tmp9120 := GTl(__e, V1312)

tmp9121 := GTl(__e, tmp9120)

tmp9122 := GHd(__e, tmp9121)

tmp9123 := GTl(__e, tmp9122)

tmp9124 := GHd(__e, tmp9123)

tmp9125 := GTl(__e, V1312)

tmp9126 := GTl(__e, tmp9125)

tmp9127 := GHd(__e, tmp9126)

tmp9128 := GTl(__e, tmp9127)

tmp9129 := GTl(__e, tmp9128)

tmp9130 := GCons(__e, sym_a_a_6, tmp9129)

return GCons(__e, tmp9124, tmp9130)


} else {
tmp9133 := GConsP(__e, V1312)

if True == tmp9133 {
tmp9131 := MakeNative1(func(__e *ControlFlow, Z1313 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4pretty_1type), Z1313)
panic("unreachable")
})

return TailCall2(__e, SymFn(symmap), tmp9131, V1312)


} else {
return V1312
}


}


panic("unreachable")
})

tmp9244 := Call2(__e, ns2_1set, symshen_4pretty_1type, tmp9119)


_ = tmp9244

tmp9245 := MakeNative0(func(__e *ControlFlow) Obj {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("type error\n"))
panic("unreachable")
})

tmp9246 := Call2(__e, ns2_1set, symshen_4type_1error, tmp9245)


_ = tmp9246

tmp9247 := MakeNative1(func(__e *ControlFlow, V1314 Obj) Obj {
tmp9248 := Call1(__e, SymFn(symshen_4klfile), V1314)


let__8948 := tmp9248
_ = let__8948

tmp9249 := Call1(__e, SymFn(symread_1file), V1314)


let__8949 := tmp9249
_ = let__8949

tmp9250 := PrimGuard2(__e, symopen, PrimOpenStream, let__8948, symout)

let__8950 := tmp9250
_ = let__8950

tmp9251 := MakeNative1(func(__e *ControlFlow, Z1319 Obj) Obj {
tmp9252 := Call1(__e, SymFn(symshen_4shen_1_6kl_1h), Z1319)


return TailCall1(__e, SymFn(symshen_4partial), tmp9252)


panic("unreachable")
})

tmp9253 := Call2(__e, SymFn(symmap), tmp9251, let__8949)


let__8951 := tmp9253
_ = let__8951

tmp9254 := Call2(__e, SymFn(symshen_4write_1kl), let__8951, let__8950)


let__8952 := tmp9254
_ = let__8952

return let__8948


panic("unreachable")
})

tmp9255 := Call2(__e, ns2_1set, symbootstrap, tmp9247)


_ = tmp9255

tmp9256 := MakeNative1(func(__e *ControlFlow, V1321 Obj) Obj {
tmp9276 := GConsP(__e, V1321)

var ifres9266 Obj

if True == tmp9276 {
tmp9274 := GHd(__e, V1321)

tmp9275 := GEq(__e, symshen_4f_1error, tmp9274)

var ifres9267 Obj

if True == tmp9275 {
tmp9272 := GTl(__e, V1321)

tmp9273 := GConsP(__e, tmp9272)

var ifres9268 Obj

if True == tmp9273 {
tmp9269 := GTl(__e, V1321)

tmp9270 := GTl(__e, tmp9269)

tmp9271 := GEq(__e, Nil, tmp9270)

ifres9268 = tmp9271


} else {
ifres9268 = False


}

ifres9267 = ifres9268


} else {
ifres9267 = False


}

ifres9266 = ifres9267


} else {
ifres9266 = False


}

if True == ifres9266 {
tmp9257 := GTl(__e, V1321)

tmp9258 := GHd(__e, tmp9257)

tmp9259 := PrimGuard1(__e, symstr, PrimStr, tmp9258)

tmp9261 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symcons) {
return PrimCons(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("partial function "), tmp9259), Nil)
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("partial function "), tmp9259)
__typedArg1 := Nil
return Call2(__e, SymFn(symcons), __typedArg0, __typedArg1)
})()

return GCons(__e, symsimple_1error, tmp9261)


} else {
tmp9264 := GConsP(__e, V1321)

if True == tmp9264 {
tmp9262 := MakeNative1(func(__e *ControlFlow, Z1322 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4partial), Z1322)
panic("unreachable")
})

return TailCall2(__e, SymFn(symmap), tmp9262, V1321)


} else {
return V1321
}


}


panic("unreachable")
})

tmp9277 := Call2(__e, ns2_1set, symshen_4partial, tmp9256)


_ = tmp9277

tmp9278 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V1325 := __self1
_ = V1325
V1326 := __self2
_ = V1326
tmp9291 := GEq(__e, Nil, V1325)

if True == tmp9291 {
return PrimGuard1(__e, symclose, PrimCloseStream, V1326)
} else {
tmp9289 := GConsP(__e, V1325)

var ifres9286 Obj

if True == tmp9289 {
tmp9287 := GHd(__e, V1325)

tmp9288 := GConsP(__e, tmp9287)

ifres9286 = tmp9288


} else {
ifres9286 = False


}

if True == ifres9286 {
tmp9279 := GTl(__e, V1325)

tmp9280 := GHd(__e, V1325)

tmp9281 := Call2(__e, SymFn(symshen_4write_1kl_1h), tmp9280, V1326)


_ = tmp9281

if SymFn(symshen_4write_1kl) == __self {
__self1, __self2 = tmp9279, V1326
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4write_1kl), tmp9279, V1326)


} else {
tmp9284 := GConsP(__e, V1325)

if True == tmp9284 {
tmp9282 := GTl(__e, V1325)

if SymFn(symshen_4write_1kl) == __self {
__self1, __self2 = tmp9282, V1326
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4write_1kl), tmp9282, V1326)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4write_1kl)
}


}


}


panic("unreachable")
})
return __self
})()

tmp9292 := Call2(__e, ns2_1set, symshen_4write_1kl, tmp9278)


_ = tmp9292

tmp9293 := MakeNative2(func(__e *ControlFlow, V1329, V1330 Obj) Obj {
tmp9326 := GConsP(__e, V1329)

var ifres9296 Obj

if True == tmp9326 {
tmp9324 := GHd(__e, V1329)

tmp9325 := GEq(__e, symdefun, tmp9324)

var ifres9297 Obj

if True == tmp9325 {
tmp9322 := GTl(__e, V1329)

tmp9323 := GConsP(__e, tmp9322)

var ifres9298 Obj

if True == tmp9323 {
tmp9319 := GTl(__e, V1329)

tmp9320 := GHd(__e, tmp9319)

tmp9321 := GEq(__e, symfail, tmp9320)

var ifres9299 Obj

if True == tmp9321 {
tmp9316 := GTl(__e, V1329)

tmp9317 := GTl(__e, tmp9316)

tmp9318 := GConsP(__e, tmp9317)

var ifres9300 Obj

if True == tmp9318 {
tmp9312 := GTl(__e, V1329)

tmp9313 := GTl(__e, tmp9312)

tmp9314 := GHd(__e, tmp9313)

tmp9315 := GEq(__e, Nil, tmp9314)

var ifres9301 Obj

if True == tmp9315 {
tmp9308 := GTl(__e, V1329)

tmp9309 := GTl(__e, tmp9308)

tmp9310 := GTl(__e, tmp9309)

tmp9311 := GConsP(__e, tmp9310)

var ifres9302 Obj

if True == tmp9311 {
tmp9303 := GTl(__e, V1329)

tmp9304 := GTl(__e, tmp9303)

tmp9305 := GTl(__e, tmp9304)

tmp9306 := GTl(__e, tmp9305)

tmp9307 := GEq(__e, Nil, tmp9306)

ifres9302 = tmp9307


} else {
ifres9302 = False


}

ifres9301 = ifres9302


} else {
ifres9301 = False


}

ifres9300 = ifres9301


} else {
ifres9300 = False


}

ifres9299 = ifres9300


} else {
ifres9299 = False


}

ifres9298 = ifres9299


} else {
ifres9298 = False


}

ifres9297 = ifres9298


} else {
ifres9297 = False


}

ifres9296 = ifres9297


} else {
ifres9296 = False


}

if True == ifres9296 {
return TailCall2(__e, SymFn(sympr), MakeString("(defun fail () shen.fail!)"), V1330)
} else {
tmp9294 := Call3(__e, SymFn(symshen_4app), V1329, MakeString("\n\n"), symshen_4r)


return TailCall2(__e, SymFn(sympr), tmp9294, V1330)


}


panic("unreachable")
})

tmp9327 := Call2(__e, ns2_1set, symshen_4write_1kl_1h, tmp9293)


_ = tmp9327

tmp9328 := MakeNative1(func(__e *ControlFlow, V1331 Obj) Obj {
tmp9337 := GEq(__e, MakeString(""), V1331)

if True == tmp9337 {
return MakeString(".kl")
} else {
tmp9335 := GEq(__e, MakeString(".shen"), V1331)

if True == tmp9335 {
return MakeString(".kl")
} else {
tmp9333 := Call1(__e, SymFn(symshen_4_7string_2), V1331)


if True == tmp9333 {
tmp9329 := Call1(__e, SymFn(symhdstr), V1331)


tmp9331 := Call1(__e, SymFn(symshen_4klfile), PrimGuard1(__e, symtlstr, PrimTailString, V1331))


return TailCall2(__e, SymFn(sym_8s), tmp9329, tmp9331)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4klfile)
}


}


}


panic("unreachable")
})

return TailCall2(__e, ns2_1set, symshen_4klfile, tmp9328)




panic("unreachable")
})

