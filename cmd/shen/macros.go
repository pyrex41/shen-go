//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var MacrosMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp8174 := MakeNative1(func(__e *ControlFlow, V7156 Obj) Obj {
tmp8175 := MakeNative1(func(__e *ControlFlow, Z7158 Obj) Obj {
return GTl(__e, Z7158)
panic("unreachable")
})

tmp8176 := GValue(__e, sym_dmacros_d)

tmp8177 := Call2(__e, SymFn(symmap), tmp8175, tmp8176)


let__8083 := tmp8177
_ = let__8083

tmp8178 := GValue(__e, symshen_4_dsource_1form_1handlers_d)

return TailCall4(__e, SymFn(symshen_4macroexpand_1h), V7156, let__8083, let__8083, tmp8178)


panic("unreachable")
})

tmp8179 := Call2(__e, ns2_1set, symmacroexpand, tmp8174)


_ = tmp8179

tmp8180 := (func() Obj {
var __self Obj
__self = MakeNative4(func(__e *ControlFlow, __self1, __self2, __self3, __self4 Obj) Obj {
__selftop:
V7171 := __self1
_ = V7171
V7172 := __self2
_ = V7172
V7173 := __self3
_ = V7173
V7174 := __self4
_ = V7174
tmp8189 := GEq(__e, Nil, V7172)

if True == tmp8189 {
return V7171
} else {
tmp8187 := GConsP(__e, V7172)

if True == tmp8187 {
tmp8181 := GHd(__e, V7172)

tmp8182 := Call3(__e, SymFn(symshen_4source_1macro_1walk), tmp8181, V7171, V7174)


let__8084 := tmp8182
_ = let__8084

tmp8185 := GEq(__e, V7171, let__8084)

if True == tmp8185 {
tmp8183 := GTl(__e, V7172)

if SymFn(symshen_4macroexpand_1h) == __self {
__self1, __self2, __self3, __self4 = V7171, tmp8183, V7173, V7174
__e.Tick()
goto __selftop
}
return TailCall4(__e, SymFn(symshen_4macroexpand_1h), V7171, tmp8183, V7173, V7174)


} else {
if SymFn(symshen_4macroexpand_1h) == __self {
__self1, __self2, __self3, __self4 = let__8084, V7173, V7173, V7174
__e.Tick()
goto __selftop
}
return TailCall4(__e, SymFn(symshen_4macroexpand_1h), let__8084, V7173, V7173, V7174)
}


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.macroexpand-h"))
}


}


panic("unreachable")
})
return __self
})()

tmp8190 := Call2(__e, ns2_1set, symshen_4macroexpand_1h, tmp8180)


_ = tmp8190

tmp8191 := MakeNative3(func(__e *ControlFlow, V7179, V7180, V7181 Obj) Obj {
tmp8200 := GEq(__e, Nil, V7181)

if True == tmp8200 {
return TailCall2(__e, SymFn(symshen_4walk), V7179, V7180)
} else {
tmp8197 := Call2(__e, SymFn(symshen_4source_1form_1handler), V7180, V7181)


tmp8198 := GConsP(__e, tmp8197)

if True == tmp8198 {
return V7180
} else {
tmp8195 := GConsP(__e, V7180)

if True == tmp8195 {
tmp8192 := MakeNative1(func(__e *ControlFlow, Z7182 Obj) Obj {
return TailCall3(__e, SymFn(symshen_4source_1macro_1walk), V7179, Z7182, V7181)
panic("unreachable")
})

tmp8193 := Call2(__e, SymFn(symmap), tmp8192, V7180)


return TailCall1(__e, V7179, tmp8193)


} else {
return TailCall1(__e, V7179, V7180)
}


}


}


panic("unreachable")
})

tmp8201 := Call2(__e, ns2_1set, symshen_4source_1macro_1walk, tmp8191)


_ = tmp8201

tmp8202 := MakeNative2(func(__e *ControlFlow, V7183, V7184 Obj) Obj {
tmp8206 := GConsP(__e, V7184)

if True == tmp8206 {
tmp8203 := MakeNative1(func(__e *ControlFlow, Z7185 Obj) Obj {
return TailCall2(__e, SymFn(symshen_4walk), V7183, Z7185)
panic("unreachable")
})

tmp8204 := Call2(__e, SymFn(symmap), tmp8203, V7184)


return TailCall1(__e, V7183, tmp8204)


} else {
return TailCall1(__e, V7183, V7184)
}


panic("unreachable")
})

tmp8207 := Call2(__e, ns2_1set, symshen_4walk, tmp8202)


_ = tmp8207

tmp8208 := MakeNative1(func(__e *ControlFlow, V7186 Obj) Obj {
tmp8209 := MakeNative0(func(__e *ControlFlow) Obj {
return V7186
panic("unreachable")
})

let__8085 := tmp8209
_ = let__8085

tmp8457 := GConsP(__e, V7186)

if True == tmp8457 {
tmp8210 := GHd(__e, V7186)

let__8086 := tmp8210
_ = let__8086

tmp8211 := GTl(__e, V7186)

let__8087 := tmp8211
_ = let__8087

tmp8455 := GEq(__e, symdefmacro, let__8086)

var ifres8453 Obj

if True == tmp8455 {
tmp8454 := GConsP(__e, let__8087)

ifres8453 = tmp8454


} else {
ifres8453 = False


}

if True == ifres8453 {
tmp8212 := GHd(__e, let__8087)

tmp8213 := GTl(__e, let__8087)

return TailCall2(__e, SymFn(symshen_4process_1def), tmp8212, tmp8213)


} else {
tmp8451 := GEq(__e, symdefcc, let__8086)

if True == tmp8451 {
return TailCall1(__e, SymFn(symshen_4yacc_1_6shen), let__8087)
} else {
tmp8449 := GEq(__e, symu_b, let__8086)

var ifres8444 Obj

if True == tmp8449 {
tmp8448 := GConsP(__e, let__8087)

var ifres8445 Obj

if True == tmp8448 {
tmp8446 := GTl(__e, let__8087)

tmp8447 := GEq(__e, Nil, tmp8446)

ifres8445 = tmp8447


} else {
ifres8445 = False


}

ifres8444 = ifres8445


} else {
ifres8444 = False


}

if True == ifres8444 {
tmp8214 := GHd(__e, let__8087)

tmp8215 := Call1(__e, SymFn(symshen_4make_1uppercase), tmp8214)


tmp8216 := GCons(__e, tmp8215, Nil)

return GCons(__e, symprotect, tmp8216)


} else {
tmp8442 := GEq(__e, symerror, let__8086)

var ifres8440 Obj

if True == tmp8442 {
tmp8441 := GConsP(__e, let__8087)

ifres8440 = tmp8441


} else {
ifres8440 = False


}

if True == ifres8440 {
tmp8217 := GHd(__e, let__8087)

tmp8218 := GTl(__e, let__8087)

tmp8219 := Call2(__e, SymFn(symshen_4mkstr), tmp8217, tmp8218)


tmp8220 := GCons(__e, tmp8219, Nil)

return GCons(__e, symsimple_1error, tmp8220)


} else {
tmp8438 := GEq(__e, symoutput, let__8086)

var ifres8436 Obj

if True == tmp8438 {
tmp8437 := GConsP(__e, let__8087)

ifres8436 = tmp8437


} else {
ifres8436 = False


}

if True == ifres8436 {
tmp8221 := GHd(__e, let__8087)

tmp8222 := GTl(__e, let__8087)

tmp8223 := Call2(__e, SymFn(symshen_4mkstr), tmp8221, tmp8222)


tmp8224 := GCons(__e, symstoutput, Nil)

tmp8225 := GCons(__e, tmp8224, Nil)

tmp8226 := GCons(__e, tmp8223, tmp8225)

return GCons(__e, sympr, tmp8226)


} else {
tmp8434 := GEq(__e, sympr, let__8086)

var ifres8429 Obj

if True == tmp8434 {
tmp8433 := GConsP(__e, let__8087)

var ifres8430 Obj

if True == tmp8433 {
tmp8431 := GTl(__e, let__8087)

tmp8432 := GEq(__e, Nil, tmp8431)

ifres8430 = tmp8432


} else {
ifres8430 = False


}

ifres8429 = ifres8430


} else {
ifres8429 = False


}

if True == ifres8429 {
tmp8227 := GHd(__e, let__8087)

tmp8228 := GCons(__e, symstoutput, Nil)

tmp8229 := GCons(__e, tmp8228, Nil)

tmp8230 := GCons(__e, tmp8227, tmp8229)

return GCons(__e, sympr, tmp8230)


} else {
tmp8427 := GEq(__e, symmake_1string, let__8086)

var ifres8425 Obj

if True == tmp8427 {
tmp8426 := GConsP(__e, let__8087)

ifres8425 = tmp8426


} else {
ifres8425 = False


}

if True == ifres8425 {
tmp8231 := GHd(__e, let__8087)

tmp8232 := GTl(__e, let__8087)

return TailCall2(__e, SymFn(symshen_4mkstr), tmp8231, tmp8232)


} else {
tmp8423 := GEq(__e, symlineread, let__8086)

var ifres8421 Obj

if True == tmp8423 {
tmp8422 := GEq(__e, Nil, let__8087)

ifres8421 = tmp8422


} else {
ifres8421 = False


}

if True == ifres8421 {
tmp8233 := GCons(__e, symstinput, Nil)

tmp8234 := GCons(__e, tmp8233, Nil)

return GCons(__e, symlineread, tmp8234)


} else {
tmp8419 := GEq(__e, syminput, let__8086)

var ifres8417 Obj

if True == tmp8419 {
tmp8418 := GEq(__e, Nil, let__8087)

ifres8417 = tmp8418


} else {
ifres8417 = False


}

if True == ifres8417 {
tmp8235 := GCons(__e, symstinput, Nil)

tmp8236 := GCons(__e, tmp8235, Nil)

return GCons(__e, syminput, tmp8236)


} else {
tmp8415 := GEq(__e, symread, let__8086)

var ifres8413 Obj

if True == tmp8415 {
tmp8414 := GEq(__e, Nil, let__8087)

ifres8413 = tmp8414


} else {
ifres8413 = False


}

if True == ifres8413 {
tmp8237 := GCons(__e, symstinput, Nil)

tmp8238 := GCons(__e, tmp8237, Nil)

return GCons(__e, symread, tmp8238)


} else {
tmp8411 := GEq(__e, syminput_7, let__8086)

var ifres8409 Obj

if True == tmp8411 {
tmp8410 := GConsP(__e, let__8087)

ifres8409 = tmp8410


} else {
ifres8409 = False


}

if True == ifres8409 {
return TailCall1(__e, SymFn(symshen_4process_1input_7), V7186)
} else {
tmp8407 := GEq(__e, symread_1byte, let__8086)

var ifres8405 Obj

if True == tmp8407 {
tmp8406 := GEq(__e, Nil, let__8087)

ifres8405 = tmp8406


} else {
ifres8405 = False


}

if True == ifres8405 {
return TailCall0(__e, SymFn(symshen_4process_1read_1byte))
} else {
tmp8403 := GEq(__e, symprolog_2, let__8086)

if True == tmp8403 {
return TailCall1(__e, SymFn(symshen_4call_1prolog), let__8087)
} else {
tmp8401 := GEq(__e, symdefprolog, let__8086)

var ifres8399 Obj

if True == tmp8401 {
tmp8400 := GConsP(__e, let__8087)

ifres8399 = tmp8400


} else {
ifres8399 = False


}

if True == ifres8399 {
tmp8239 := GHd(__e, let__8087)

tmp8240 := GTl(__e, let__8087)

return TailCall2(__e, SymFn(symshen_4compile_1prolog), tmp8239, tmp8240)


} else {
tmp8397 := GEq(__e, symdatatype, let__8086)

var ifres8395 Obj

if True == tmp8397 {
tmp8396 := GConsP(__e, let__8087)

ifres8395 = tmp8396


} else {
ifres8395 = False


}

if True == ifres8395 {
tmp8241 := GHd(__e, let__8087)

tmp8242 := GTl(__e, let__8087)

return TailCall2(__e, SymFn(symshen_4process_1datatype), tmp8241, tmp8242)


} else {
tmp8393 := GEq(__e, sym_8s, let__8086)

if True == tmp8393 {
return TailCall1(__e, SymFn(symshen_4process_1_8s), V7186)
} else {
tmp8391 := GEq(__e, symsynonyms, let__8086)

if True == tmp8391 {
return TailCall1(__e, SymFn(symshen_4process_1synonyms), let__8087)
} else {
tmp8389 := GEq(__e, symnl, let__8086)

var ifres8387 Obj

if True == tmp8389 {
tmp8388 := GEq(__e, Nil, let__8087)

ifres8387 = tmp8388


} else {
ifres8387 = False


}

if True == ifres8387 {
tmp8243 := GCons(__e, MakeInteger(1), Nil)

return GCons(__e, symnl, tmp8243)


} else {
tmp8385 := GEq(__e, symlet, let__8086)

if True == tmp8385 {
return TailCall1(__e, SymFn(symshen_4process_1let), V7186)
} else {
tmp8383 := GEq(__e, sym_c_4, let__8086)

if True == tmp8383 {
return TailCall1(__e, SymFn(symshen_4process_1lambda), V7186)
} else {
tmp8381 := GEq(__e, symcases, let__8086)

if True == tmp8381 {
return TailCall1(__e, SymFn(symshen_4process_1cases), V7186)
} else {
tmp8379 := GEq(__e, symtime, let__8086)

var ifres8374 Obj

if True == tmp8379 {
tmp8378 := GConsP(__e, let__8087)

var ifres8375 Obj

if True == tmp8378 {
tmp8376 := GTl(__e, let__8087)

tmp8377 := GEq(__e, Nil, tmp8376)

ifres8375 = tmp8377


} else {
ifres8375 = False


}

ifres8374 = ifres8375


} else {
ifres8374 = False


}

if True == ifres8374 {
tmp8244 := GHd(__e, let__8087)

return TailCall1(__e, SymFn(symshen_4process_1time), tmp8244)


} else {
tmp8372 := GEq(__e, symput, let__8086)

var ifres8361 Obj

if True == tmp8372 {
tmp8371 := GConsP(__e, let__8087)

var ifres8362 Obj

if True == tmp8371 {
tmp8363 := GTl(__e, let__8087)

let__8088 := tmp8363
_ = let__8088

tmp8370 := GConsP(__e, let__8088)

var ifres8364 Obj

if True == tmp8370 {
tmp8365 := GTl(__e, let__8088)

let__8089 := tmp8365
_ = let__8089

tmp8369 := GConsP(__e, let__8089)

var ifres8366 Obj

if True == tmp8369 {
tmp8367 := GTl(__e, let__8089)

tmp8368 := GEq(__e, Nil, tmp8367)

ifres8366 = tmp8368


} else {
ifres8366 = False


}

ifres8364 = ifres8366


} else {
ifres8364 = False


}

ifres8362 = ifres8364


} else {
ifres8362 = False


}

ifres8361 = ifres8362


} else {
ifres8361 = False


}

if True == ifres8361 {
tmp8245 := GTl(__e, let__8087)

let__8090 := tmp8245
_ = let__8090

tmp8246 := GHd(__e, let__8087)

tmp8247 := GHd(__e, let__8090)

tmp8248 := GTl(__e, let__8090)

tmp8249 := GHd(__e, tmp8248)

tmp8250 := GCons(__e, sym_dproperty_1vector_d, Nil)

tmp8251 := GCons(__e, symvalue, tmp8250)

tmp8252 := GCons(__e, tmp8251, Nil)

tmp8253 := GCons(__e, tmp8249, tmp8252)

tmp8254 := GCons(__e, tmp8247, tmp8253)

tmp8255 := GCons(__e, tmp8246, tmp8254)

return GCons(__e, symput, tmp8255)


} else {
tmp8359 := GEq(__e, symget, let__8086)

var ifres8351 Obj

if True == tmp8359 {
tmp8358 := GConsP(__e, let__8087)

var ifres8352 Obj

if True == tmp8358 {
tmp8353 := GTl(__e, let__8087)

let__8091 := tmp8353
_ = let__8091

tmp8357 := GConsP(__e, let__8091)

var ifres8354 Obj

if True == tmp8357 {
tmp8355 := GTl(__e, let__8091)

tmp8356 := GEq(__e, Nil, tmp8355)

ifres8354 = tmp8356


} else {
ifres8354 = False


}

ifres8352 = ifres8354


} else {
ifres8352 = False


}

ifres8351 = ifres8352


} else {
ifres8351 = False


}

if True == ifres8351 {
tmp8256 := GHd(__e, let__8087)

tmp8257 := GTl(__e, let__8087)

tmp8258 := GHd(__e, tmp8257)

tmp8259 := GCons(__e, sym_dproperty_1vector_d, Nil)

tmp8260 := GCons(__e, symvalue, tmp8259)

tmp8261 := GCons(__e, tmp8260, Nil)

tmp8262 := GCons(__e, tmp8258, tmp8261)

tmp8263 := GCons(__e, tmp8256, tmp8262)

return GCons(__e, symget, tmp8263)


} else {
tmp8349 := GEq(__e, symunput, let__8086)

var ifres8341 Obj

if True == tmp8349 {
tmp8348 := GConsP(__e, let__8087)

var ifres8342 Obj

if True == tmp8348 {
tmp8343 := GTl(__e, let__8087)

let__8092 := tmp8343
_ = let__8092

tmp8347 := GConsP(__e, let__8092)

var ifres8344 Obj

if True == tmp8347 {
tmp8345 := GTl(__e, let__8092)

tmp8346 := GEq(__e, Nil, tmp8345)

ifres8344 = tmp8346


} else {
ifres8344 = False


}

ifres8342 = ifres8344


} else {
ifres8342 = False


}

ifres8341 = ifres8342


} else {
ifres8341 = False


}

if True == ifres8341 {
tmp8264 := GHd(__e, let__8087)

tmp8265 := GTl(__e, let__8087)

tmp8266 := GHd(__e, tmp8265)

tmp8267 := GCons(__e, sym_dproperty_1vector_d, Nil)

tmp8268 := GCons(__e, symvalue, tmp8267)

tmp8269 := GCons(__e, tmp8268, Nil)

tmp8270 := GCons(__e, tmp8266, tmp8269)

tmp8271 := GCons(__e, tmp8264, tmp8270)

return GCons(__e, symunput, tmp8271)


} else {
tmp8339 := GEq(__e, symshen_4_8c, let__8086)

var ifres8334 Obj

if True == tmp8339 {
tmp8338 := GConsP(__e, let__8087)

var ifres8335 Obj

if True == tmp8338 {
tmp8336 := GTl(__e, let__8087)

tmp8337 := GEq(__e, Nil, tmp8336)

ifres8335 = tmp8337


} else {
ifres8335 = False


}

ifres8334 = ifres8335


} else {
ifres8334 = False


}

if True == ifres8334 {
tmp8272 := GHd(__e, let__8087)

return TailCall1(__e, SymFn(symshen_4rcons__form), tmp8272)


} else {
tmp8273 := MakeNative0(func(__e *ControlFlow) Obj {
tmp8297 := GConsP(__e, let__8087)

var ifres8281 Obj

if True == tmp8297 {
tmp8282 := GTl(__e, let__8087)

let__8094 := tmp8282
_ = let__8094

tmp8296 := GConsP(__e, let__8094)

var ifres8283 Obj

if True == tmp8296 {
tmp8294 := GTl(__e, let__8094)

tmp8295 := GConsP(__e, tmp8294)

var ifres8284 Obj

if True == tmp8295 {
tmp8285 := GCons(__e, symdo, Nil)

tmp8286 := GCons(__e, sym_d, tmp8285)

tmp8287 := GCons(__e, sym_7, tmp8286)

tmp8288 := GCons(__e, symor, tmp8287)

tmp8289 := GCons(__e, symand, tmp8288)

tmp8290 := GCons(__e, symappend, tmp8289)

tmp8291 := GCons(__e, sym_8v, tmp8290)

tmp8292 := GCons(__e, sym_8p, tmp8291)

tmp8293 := Call2(__e, SymFn(symelement_2), let__8086, tmp8292)


ifres8284 = tmp8293


} else {
ifres8284 = False


}

ifres8283 = ifres8284


} else {
ifres8283 = False


}

ifres8281 = ifres8283


} else {
ifres8281 = False


}

if True == ifres8281 {
tmp8274 := GHd(__e, let__8087)

tmp8275 := GTl(__e, let__8087)

tmp8276 := GCons(__e, let__8086, tmp8275)

tmp8277 := Call1(__e, SymFn(symshen_4process_1assoc), tmp8276)


tmp8278 := GCons(__e, tmp8277, Nil)

tmp8279 := GCons(__e, tmp8274, tmp8278)

return GCons(__e, let__8086, tmp8279)


} else {
return TailCall1(__e, SymFn(symthaw), let__8085)
}


panic("unreachable")
})

let__8093 := tmp8273
_ = let__8093

tmp8332 := GEq(__e, symshen_4_8ch, let__8086)

if True == tmp8332 {
tmp8330 := GConsP(__e, let__8087)

if True == tmp8330 {
tmp8298 := GHd(__e, let__8087)

let__8095 := tmp8298
_ = let__8095

tmp8299 := GTl(__e, let__8087)

let__8096 := tmp8299
_ = let__8096

tmp8328 := GConsP(__e, let__8095)

var ifres8313 Obj

if True == tmp8328 {
tmp8314 := GTl(__e, let__8095)

let__8097 := tmp8314
_ = let__8097

tmp8327 := GConsP(__e, let__8097)

var ifres8315 Obj

if True == tmp8327 {
tmp8316 := GTl(__e, let__8097)

let__8098 := tmp8316
_ = let__8098

tmp8326 := GConsP(__e, let__8098)

var ifres8317 Obj

if True == tmp8326 {
tmp8324 := GTl(__e, let__8098)

tmp8325 := GEq(__e, Nil, tmp8324)

var ifres8318 Obj

if True == tmp8325 {
tmp8323 := GEq(__e, Nil, let__8096)

var ifres8319 Obj

if True == tmp8323 {
tmp8320 := GHd(__e, let__8097)

tmp8321 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp8322 := GEq(__e, tmp8320, tmp8321)

ifres8319 = tmp8322


} else {
ifres8319 = False


}

ifres8318 = ifres8319


} else {
ifres8318 = False


}

ifres8317 = ifres8318


} else {
ifres8317 = False


}

ifres8315 = ifres8317


} else {
ifres8315 = False


}

ifres8313 = ifres8315


} else {
ifres8313 = False


}

if True == ifres8313 {
tmp8300 := GTl(__e, let__8095)

let__8099 := tmp8300
_ = let__8099

tmp8301 := GHd(__e, let__8095)

tmp8302 := GHd(__e, let__8099)

tmp8303 := GTl(__e, let__8099)

tmp8304 := GCons(__e, sym_7, tmp8303)

tmp8305 := GCons(__e, tmp8304, Nil)

tmp8306 := GCons(__e, tmp8302, tmp8305)

tmp8307 := GCons(__e, tmp8301, tmp8306)

tmp8308 := GCons(__e, tmp8307, Nil)

tmp8309 := GCons(__e, sym_1, tmp8308)

return TailCall1(__e, SymFn(symshen_4cons_1form_1respect_1modes), tmp8309)


} else {
tmp8311 := GEq(__e, Nil, let__8096)

if True == tmp8311 {
return TailCall1(__e, SymFn(symshen_4cons_1form_1respect_1modes), let__8095)
} else {
return TailCall1(__e, SymFn(symthaw), let__8093)
}


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8093)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8093)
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


}


}


}


}


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8085)
}


panic("unreachable")
})

tmp8458 := Call2(__e, ns2_1set, symshen_4macros, tmp8208)


_ = tmp8458

tmp8459 := MakeNative1(func(__e *ControlFlow, V7203 Obj) Obj {
tmp8460 := MakeNative0(func(__e *ControlFlow) Obj {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4process_1input_7)
panic("unreachable")
})

let__8100 := tmp8460
_ = let__8100

tmp8483 := GConsP(__e, V7203)

if True == tmp8483 {
tmp8461 := GTl(__e, V7203)

let__8101 := tmp8461
_ = let__8101

tmp8480 := GHd(__e, V7203)

tmp8481 := GEq(__e, syminput_7, tmp8480)

if True == tmp8481 {
tmp8478 := GConsP(__e, let__8101)

if True == tmp8478 {
tmp8462 := GHd(__e, let__8101)

let__8102 := tmp8462
_ = let__8102

tmp8463 := GTl(__e, let__8101)

let__8103 := tmp8463
_ = let__8103

tmp8476 := GEq(__e, Nil, let__8103)

if True == tmp8476 {
tmp8464 := Call1(__e, SymFn(symshen_4rcons__form), let__8102)


tmp8465 := GCons(__e, symstinput, Nil)

tmp8466 := GCons(__e, tmp8465, Nil)

tmp8467 := GCons(__e, tmp8464, tmp8466)

return GCons(__e, symshen_4input_1h_7, tmp8467)


} else {
tmp8474 := GConsP(__e, let__8103)

var ifres8471 Obj

if True == tmp8474 {
tmp8472 := GTl(__e, let__8103)

tmp8473 := GEq(__e, Nil, tmp8472)

ifres8471 = tmp8473


} else {
ifres8471 = False


}

if True == ifres8471 {
tmp8468 := Call1(__e, SymFn(symshen_4rcons__form), let__8102)


tmp8469 := GCons(__e, tmp8468, let__8103)

return GCons(__e, symshen_4input_1h_7, tmp8469)


} else {
return TailCall1(__e, SymFn(symthaw), let__8100)
}


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8100)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8100)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8100)
}


panic("unreachable")
})

tmp8484 := Call2(__e, ns2_1set, symshen_4process_1input_7, tmp8459)


_ = tmp8484

tmp8485 := MakeNative1(func(__e *ControlFlow, V7210 Obj) Obj {
tmp8486 := MakeNative0(func(__e *ControlFlow) Obj {
return V7210
panic("unreachable")
})

let__8104 := tmp8486
_ = let__8104

tmp8521 := GConsP(__e, V7210)

if True == tmp8521 {
tmp8487 := GHd(__e, V7210)

let__8105 := tmp8487
_ = let__8105

tmp8488 := GTl(__e, V7210)

let__8106 := tmp8488
_ = let__8106

tmp8519 := GEq(__e, sym_7, let__8105)

var ifres8514 Obj

if True == tmp8519 {
tmp8518 := GConsP(__e, let__8106)

var ifres8515 Obj

if True == tmp8518 {
tmp8516 := GTl(__e, let__8106)

tmp8517 := GEq(__e, Nil, tmp8516)

ifres8515 = tmp8517


} else {
ifres8515 = False


}

ifres8514 = ifres8515


} else {
ifres8514 = False


}

if True == ifres8514 {
tmp8489 := GHd(__e, let__8106)

tmp8490 := Call1(__e, SymFn(symshen_4cons_1form_1respect_1modes), tmp8489)


tmp8491 := GCons(__e, tmp8490, Nil)

return GCons(__e, sym_7, tmp8491)


} else {
tmp8512 := GEq(__e, sym_1, let__8105)

var ifres8507 Obj

if True == tmp8512 {
tmp8511 := GConsP(__e, let__8106)

var ifres8508 Obj

if True == tmp8511 {
tmp8509 := GTl(__e, let__8106)

tmp8510 := GEq(__e, Nil, tmp8509)

ifres8508 = tmp8510


} else {
ifres8508 = False


}

ifres8507 = ifres8508


} else {
ifres8507 = False


}

if True == ifres8507 {
tmp8492 := GHd(__e, let__8106)

tmp8493 := Call1(__e, SymFn(symshen_4cons_1form_1respect_1modes), tmp8492)


tmp8494 := GCons(__e, tmp8493, Nil)

return GCons(__e, sym_1, tmp8494)


} else {
tmp8505 := GEq(__e, symbar_b, let__8105)

var ifres8500 Obj

if True == tmp8505 {
tmp8504 := GConsP(__e, let__8106)

var ifres8501 Obj

if True == tmp8504 {
tmp8502 := GTl(__e, let__8106)

tmp8503 := GEq(__e, Nil, tmp8502)

ifres8501 = tmp8503


} else {
ifres8501 = False


}

ifres8500 = ifres8501


} else {
ifres8500 = False


}

if True == ifres8500 {
return GHd(__e, let__8106)
} else {
tmp8495 := Call1(__e, SymFn(symshen_4cons_1form_1respect_1modes), let__8105)


tmp8496 := Call1(__e, SymFn(symshen_4cons_1form_1respect_1modes), let__8106)


tmp8497 := GCons(__e, tmp8496, Nil)

tmp8498 := GCons(__e, tmp8495, tmp8497)

return GCons(__e, symcons, tmp8498)


}


}


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8104)
}


panic("unreachable")
})

tmp8522 := Call2(__e, ns2_1set, symshen_4cons_1form_1respect_1modes, tmp8485)


_ = tmp8522

tmp8523 := MakeNative2(func(__e *ControlFlow, V7214, V7215 Obj) Obj {
tmp8524 := GCons(__e, symX, Nil)

tmp8525 := GCons(__e, sym_1_6, tmp8524)

tmp8526 := GCons(__e, symX, tmp8525)

let__8107 := tmp8526
_ = let__8107

tmp8527 := Call2(__e, SymFn(symappend), V7215, let__8107)


tmp8528 := GCons(__e, V7214, tmp8527)

tmp8529 := GCons(__e, symdefine, tmp8528)

tmp8530 := Call1(__e, SymFn(symeval), tmp8529)


let__8108 := tmp8530
_ = let__8108

tmp8531 := Call1(__e, SymFn(symfn), V7214)


tmp8532 := Call2(__e, SymFn(symshen_4record_1macro), V7214, tmp8531)


let__8109 := tmp8532
_ = let__8109

return V7214


panic("unreachable")
})

tmp8533 := Call2(__e, ns2_1set, symshen_4process_1def, tmp8523)


_ = tmp8533

tmp8534 := MakeNative1(func(__e *ControlFlow, V7219 Obj) Obj {
tmp8562 := GConsP(__e, V7219)

var ifres8547 Obj

if True == tmp8562 {
tmp8548 := GTl(__e, V7219)

let__8110 := tmp8548
_ = let__8110

tmp8560 := GHd(__e, V7219)

tmp8561 := GEq(__e, symlet, tmp8560)

var ifres8549 Obj

if True == tmp8561 {
tmp8559 := GConsP(__e, let__8110)

var ifres8550 Obj

if True == tmp8559 {
tmp8551 := GTl(__e, let__8110)

let__8111 := tmp8551
_ = let__8111

tmp8558 := GConsP(__e, let__8111)

var ifres8552 Obj

if True == tmp8558 {
tmp8553 := GTl(__e, let__8111)

let__8112 := tmp8553
_ = let__8112

tmp8557 := GConsP(__e, let__8112)

var ifres8554 Obj

if True == tmp8557 {
tmp8555 := GTl(__e, let__8112)

tmp8556 := GConsP(__e, tmp8555)

ifres8554 = tmp8556


} else {
ifres8554 = False


}

ifres8552 = ifres8554


} else {
ifres8552 = False


}

ifres8550 = ifres8552


} else {
ifres8550 = False


}

ifres8549 = ifres8550


} else {
ifres8549 = False


}

ifres8547 = ifres8549


} else {
ifres8547 = False


}

if True == ifres8547 {
tmp8535 := GTl(__e, V7219)

let__8113 := tmp8535
_ = let__8113

tmp8536 := GHd(__e, let__8113)

tmp8537 := GTl(__e, let__8113)

tmp8538 := GHd(__e, tmp8537)

tmp8539 := GTl(__e, let__8113)

tmp8540 := GTl(__e, tmp8539)

tmp8541 := GCons(__e, symlet, tmp8540)

tmp8542 := Call1(__e, SymFn(symshen_4process_1let), tmp8541)


tmp8543 := GCons(__e, tmp8542, Nil)

tmp8544 := GCons(__e, tmp8538, tmp8543)

tmp8545 := GCons(__e, tmp8536, tmp8544)

return GCons(__e, symlet, tmp8545)


} else {
return V7219
}


panic("unreachable")
})

tmp8563 := Call2(__e, ns2_1set, symshen_4process_1let, tmp8534)


_ = tmp8563

tmp8564 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V7224 := __self1
_ = V7224
tmp8565 := MakeNative0(func(__e *ControlFlow) Obj {
return V7224
panic("unreachable")
})

let__8114 := tmp8565
_ = let__8114

tmp8594 := GConsP(__e, V7224)

if True == tmp8594 {
tmp8566 := GTl(__e, V7224)

let__8115 := tmp8566
_ = let__8115

tmp8591 := GHd(__e, V7224)

tmp8592 := GEq(__e, sym_8s, tmp8591)

if True == tmp8592 {
tmp8589 := GConsP(__e, let__8115)

if True == tmp8589 {
tmp8567 := GHd(__e, let__8115)

let__8116 := tmp8567
_ = let__8116

tmp8568 := GTl(__e, let__8115)

let__8117 := tmp8568
_ = let__8117

tmp8587 := GConsP(__e, let__8117)

if True == tmp8587 {
tmp8569 := GTl(__e, let__8117)

let__8118 := tmp8569
_ = let__8118

tmp8585 := GConsP(__e, let__8118)

if True == tmp8585 {
tmp8570 := GCons(__e, sym_8s, let__8117)

tmp8571 := Call1(__e, SymFn(symshen_4process_1_8s), tmp8570)


tmp8572 := GCons(__e, tmp8571, Nil)

tmp8573 := GCons(__e, let__8116, tmp8572)

return GCons(__e, sym_8s, tmp8573)


} else {
tmp8583 := GEq(__e, Nil, let__8118)

var ifres8581 Obj

if True == tmp8583 {
tmp8582 := PrimGuard1(__e, symstring_2, PrimIsString, let__8116)

ifres8581 = tmp8582


} else {
ifres8581 = False


}

if True == ifres8581 {
tmp8574 := Call1(__e, SymFn(symexplode), let__8116)


let__8119 := tmp8574
_ = let__8119

tmp8578 := Call1(__e, SymFn(symlength), let__8119)


if True == GGt(__e, tmp8578, MakeInteger(1)) {
tmp8575 := Call2(__e, SymFn(symappend), let__8119, let__8117)


tmp8576 := GCons(__e, sym_8s, tmp8575)

if SymFn(symshen_4process_1_8s) == __self {
__self1 = tmp8576
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4process_1_8s), tmp8576)


} else {
return V7224
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8114)
}


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8114)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8114)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8114)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8114)
}


panic("unreachable")
})
return __self
})()

tmp8595 := Call2(__e, ns2_1set, symshen_4process_1_8s, tmp8564)


_ = tmp8595

tmp8596 := MakeNative2(func(__e *ControlFlow, V7234, V7235 Obj) Obj {
tmp8597 := Call1(__e, SymFn(symshen_4intern_1type), V7234)


let__8120 := tmp8597
_ = let__8120

tmp8598 := MakeNative1(func(__e *ControlFlow, Z7238 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4_5datatype_6), Z7238)
panic("unreachable")
})

tmp8599 := GCons(__e, let__8120, V7235)

tmp8600 := Call2(__e, SymFn(symcompile), tmp8598, tmp8599)


let__8121 := tmp8600
_ = let__8121

return let__8120


panic("unreachable")
})

tmp8601 := Call2(__e, ns2_1set, symshen_4process_1datatype, tmp8596)


_ = tmp8601

tmp8602 := MakeNative1(func(__e *ControlFlow, V7239 Obj) Obj {
tmp8603 := PrimGuard1(__e, symstr, PrimStr, V7239)

return (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symintern) {
return PrimIntern(PrimGuard2(__e, symcn, PrimStringConcat, tmp8603, MakeString("#type")))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, tmp8603, MakeString("#type"))
return Call1(__e, SymFn(symintern), __typedArg0)
})()


panic("unreachable")
})

tmp8605 := Call2(__e, ns2_1set, symshen_4intern_1type, tmp8602)


_ = tmp8605

tmp8606 := MakeNative1(func(__e *ControlFlow, V7240 Obj) Obj {
tmp8607 := GValue(__e, symshen_4_dsynonyms_d)

tmp8608 := Call2(__e, SymFn(symappend), V7240, tmp8607)


tmp8609 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsynonyms_d, tmp8608)

return TailCall1(__e, SymFn(symshen_4synonyms_1h), tmp8609)


panic("unreachable")
})

tmp8610 := Call2(__e, ns2_1set, symshen_4process_1synonyms, tmp8606)


_ = tmp8610

tmp8611 := MakeNative1(func(__e *ControlFlow, V7243 Obj) Obj {
tmp8642 := GConsP(__e, V7243)

var ifres8621 Obj

if True == tmp8642 {
tmp8622 := GTl(__e, V7243)

let__8122 := tmp8622
_ = let__8122

tmp8640 := GHd(__e, V7243)

tmp8641 := GEq(__e, symdefun, tmp8640)

var ifres8623 Obj

if True == tmp8641 {
tmp8639 := GConsP(__e, let__8122)

var ifres8624 Obj

if True == tmp8639 {
tmp8625 := GTl(__e, let__8122)

let__8123 := tmp8625
_ = let__8123

tmp8638 := GConsP(__e, let__8123)

var ifres8626 Obj

if True == tmp8638 {
tmp8627 := GHd(__e, let__8123)

let__8124 := tmp8627
_ = let__8124

tmp8628 := GTl(__e, let__8123)

let__8125 := tmp8628
_ = let__8125

tmp8637 := GConsP(__e, let__8124)

var ifres8629 Obj

if True == tmp8637 {
tmp8635 := GTl(__e, let__8124)

tmp8636 := GEq(__e, Nil, tmp8635)

var ifres8630 Obj

if True == tmp8636 {
tmp8634 := GConsP(__e, let__8125)

var ifres8631 Obj

if True == tmp8634 {
tmp8632 := GTl(__e, let__8125)

tmp8633 := GEq(__e, Nil, tmp8632)

ifres8631 = tmp8633


} else {
ifres8631 = False


}

ifres8630 = ifres8631


} else {
ifres8630 = False


}

ifres8629 = ifres8630


} else {
ifres8629 = False


}

ifres8626 = ifres8629


} else {
ifres8626 = False


}

ifres8624 = ifres8626


} else {
ifres8624 = False


}

ifres8623 = ifres8624


} else {
ifres8623 = False


}

ifres8621 = ifres8623


} else {
ifres8621 = False


}

if True == ifres8621 {
tmp8612 := GTl(__e, V7243)

let__8126 := tmp8612
_ = let__8126

tmp8613 := GTl(__e, let__8126)

tmp8614 := GHd(__e, tmp8613)

tmp8615 := GHd(__e, tmp8614)

tmp8616 := GTl(__e, let__8126)

tmp8617 := GTl(__e, tmp8616)

tmp8618 := GCons(__e, tmp8615, tmp8617)

tmp8619 := GCons(__e, sym_c_4, tmp8618)

return TailCall1(__e, SymFn(symeval), tmp8619)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4lambda_1of_1defun)
}


panic("unreachable")
})

tmp8643 := Call2(__e, ns2_1set, symshen_4lambda_1of_1defun, tmp8611)


_ = tmp8643

tmp8644 := MakeNative1(func(__e *ControlFlow, V7249 Obj) Obj {
tmp8645 := MakeNative1(func(__e *ControlFlow, Z7251 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4curry_1type), Z7251)
panic("unreachable")
})

tmp8646 := Call2(__e, SymFn(symmap), tmp8645, V7249)


let__8127 := tmp8646
_ = let__8127

tmp8647 := Call1(__e, SymFn(symshen_4compile_1synonyms), let__8127)


tmp8648 := Call2(__e, SymFn(symshen_4shendef_1_6kldef), symshen_4demod, tmp8647)


tmp8649 := Call1(__e, SymFn(symshen_4lambda_1of_1defun), tmp8648)


let__8128 := tmp8649
_ = let__8128

tmp8650 := PrimGuard2(__e, symset, PrimSet, symshen_4_ddemodulation_1function_d, let__8128)

let__8129 := tmp8650
_ = let__8129

return symsynonyms


panic("unreachable")
})

tmp8651 := Call2(__e, ns2_1set, symshen_4synonyms_1h, tmp8644)


_ = tmp8651

tmp8652 := MakeNative1(func(__e *ControlFlow, V7256 Obj) Obj {
tmp8671 := GEq(__e, Nil, V7256)

if True == tmp8671 {
tmp8653 := Call1(__e, SymFn(symgensym), symX)


let__8130 := tmp8653
_ = let__8130

tmp8654 := GCons(__e, let__8130, Nil)

tmp8655 := GCons(__e, sym_1_6, tmp8654)

return GCons(__e, let__8130, tmp8655)


} else {
tmp8669 := GConsP(__e, V7256)

var ifres8666 Obj

if True == tmp8669 {
tmp8667 := GTl(__e, V7256)

tmp8668 := GConsP(__e, tmp8667)

ifres8666 = tmp8668


} else {
ifres8666 = False


}

if True == ifres8666 {
tmp8656 := GTl(__e, V7256)

let__8131 := tmp8656
_ = let__8131

tmp8657 := GHd(__e, V7256)

tmp8658 := Call1(__e, SymFn(symshen_4rcons__form), tmp8657)


tmp8659 := GHd(__e, let__8131)

tmp8660 := Call1(__e, SymFn(symshen_4rcons__form), tmp8659)


tmp8661 := GTl(__e, let__8131)

tmp8662 := Call1(__e, SymFn(symshen_4compile_1synonyms), tmp8661)


tmp8663 := GCons(__e, tmp8660, tmp8662)

tmp8664 := GCons(__e, sym_1_6, tmp8663)

return GCons(__e, tmp8658, tmp8664)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("synonyms requires an even number of arguments\n"))
}


}


panic("unreachable")
})

tmp8672 := Call2(__e, ns2_1set, symshen_4compile_1synonyms, tmp8652)


_ = tmp8672

tmp8673 := MakeNative1(func(__e *ControlFlow, V7259 Obj) Obj {
tmp8674 := MakeNative0(func(__e *ControlFlow) Obj {
return V7259
panic("unreachable")
})

let__8132 := tmp8674
_ = let__8132

tmp8698 := GConsP(__e, V7259)

if True == tmp8698 {
tmp8675 := GTl(__e, V7259)

let__8133 := tmp8675
_ = let__8133

tmp8695 := GHd(__e, V7259)

tmp8696 := GEq(__e, sym_c_4, tmp8695)

if True == tmp8696 {
tmp8693 := GConsP(__e, let__8133)

if True == tmp8693 {
tmp8676 := GHd(__e, let__8133)

let__8134 := tmp8676
_ = let__8134

tmp8677 := GTl(__e, let__8133)

let__8135 := tmp8677
_ = let__8135

tmp8691 := GConsP(__e, let__8135)

if True == tmp8691 {
tmp8678 := GTl(__e, let__8135)

let__8136 := tmp8678
_ = let__8136

tmp8689 := GConsP(__e, let__8136)

if True == tmp8689 {
tmp8679 := GCons(__e, sym_c_4, let__8135)

tmp8680 := Call1(__e, SymFn(symshen_4process_1lambda), tmp8679)


tmp8681 := GCons(__e, tmp8680, Nil)

tmp8682 := GCons(__e, let__8134, tmp8681)

return GCons(__e, symlambda, tmp8682)


} else {
tmp8687 := GEq(__e, Nil, let__8136)

if True == tmp8687 {
tmp8685 := PrimGuard1(__e, symvariable_2, PrimIsVariable, let__8134)

if True == tmp8685 {
return GCons(__e, symlambda, let__8133)
} else {
tmp8683 := Call3(__e, SymFn(symshen_4app), let__8134, MakeString(" is not a variable\n"), symshen_4s)


return PrimGuard1(__e, symsimple_1error, PrimSimpleError, tmp8683)


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8132)
}


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8132)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8132)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8132)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8132)
}


panic("unreachable")
})

tmp8699 := Call2(__e, ns2_1set, symshen_4process_1lambda, tmp8673)


_ = tmp8699

tmp8700 := MakeNative1(func(__e *ControlFlow, V7270 Obj) Obj {
tmp8701 := MakeNative0(func(__e *ControlFlow) Obj {
return V7270
panic("unreachable")
})

let__8137 := tmp8701
_ = let__8137

tmp8734 := GConsP(__e, V7270)

if True == tmp8734 {
tmp8702 := GTl(__e, V7270)

let__8138 := tmp8702
_ = let__8138

tmp8731 := GHd(__e, V7270)

tmp8732 := GEq(__e, symcases, tmp8731)

if True == tmp8732 {
tmp8729 := GConsP(__e, let__8138)

if True == tmp8729 {
tmp8703 := GHd(__e, let__8138)

let__8139 := tmp8703
_ = let__8139

tmp8704 := GTl(__e, let__8138)

let__8140 := tmp8704
_ = let__8140

tmp8727 := GEq(__e, True, let__8139)

var ifres8725 Obj

if True == tmp8727 {
tmp8726 := GConsP(__e, let__8140)

ifres8725 = tmp8726


} else {
ifres8725 = False


}

if True == ifres8725 {
return GHd(__e, let__8140)
} else {
tmp8705 := MakeNative0(func(__e *ControlFlow) Obj {
tmp8707 := GEq(__e, Nil, let__8140)

if True == tmp8707 {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("error: odd number of case elements\n"))
} else {
return TailCall1(__e, SymFn(symthaw), let__8137)
}


panic("unreachable")
})

let__8141 := tmp8705
_ = let__8141

tmp8723 := GConsP(__e, let__8140)

if True == tmp8723 {
tmp8708 := GHd(__e, let__8140)

let__8142 := tmp8708
_ = let__8142

tmp8709 := GTl(__e, let__8140)

let__8143 := tmp8709
_ = let__8143

tmp8721 := GEq(__e, Nil, let__8143)

if True == tmp8721 {
tmp8710 := GCons(__e, MakeString("error: cases exhausted"), Nil)

tmp8711 := GCons(__e, symsimple_1error, tmp8710)

tmp8712 := GCons(__e, tmp8711, Nil)

tmp8713 := GCons(__e, let__8142, tmp8712)

tmp8714 := GCons(__e, let__8139, tmp8713)

return GCons(__e, symif, tmp8714)


} else {
tmp8715 := GCons(__e, symcases, let__8143)

tmp8716 := Call1(__e, SymFn(symshen_4process_1cases), tmp8715)


tmp8717 := GCons(__e, tmp8716, Nil)

tmp8718 := GCons(__e, let__8142, tmp8717)

tmp8719 := GCons(__e, let__8139, tmp8718)

return GCons(__e, symif, tmp8719)


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8141)
}


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8137)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8137)
}


} else {
return TailCall1(__e, SymFn(symthaw), let__8137)
}


panic("unreachable")
})

tmp8735 := Call2(__e, ns2_1set, symshen_4process_1cases, tmp8700)


_ = tmp8735

tmp8736 := MakeNative1(func(__e *ControlFlow, V7280 Obj) Obj {
tmp8737 := GCons(__e, symrun, Nil)

tmp8738 := GCons(__e, symget_1time, tmp8737)

tmp8739 := GCons(__e, symrun, Nil)

tmp8740 := GCons(__e, symget_1time, tmp8739)

tmp8741 := GCons(__e, symStart, Nil)

tmp8742 := GCons(__e, symFinish, tmp8741)

tmp8743 := GCons(__e, sym_1, tmp8742)

tmp8744 := GCons(__e, symTime, Nil)

tmp8745 := GCons(__e, symstr, tmp8744)

tmp8746 := GCons(__e, MakeString(" secs\n"), Nil)

tmp8747 := GCons(__e, tmp8745, tmp8746)

tmp8748 := GCons(__e, symcn, tmp8747)

tmp8749 := GCons(__e, tmp8748, Nil)

tmp8750 := GCons(__e, MakeString("\nrun time: "), tmp8749)

tmp8751 := GCons(__e, symcn, tmp8750)

tmp8752 := GCons(__e, symstoutput, Nil)

tmp8753 := GCons(__e, tmp8752, Nil)

tmp8754 := GCons(__e, tmp8751, tmp8753)

tmp8755 := GCons(__e, sympr, tmp8754)

tmp8756 := GCons(__e, symResult, Nil)

tmp8757 := GCons(__e, tmp8755, tmp8756)

tmp8758 := GCons(__e, symMessage, tmp8757)

tmp8759 := GCons(__e, tmp8743, tmp8758)

tmp8760 := GCons(__e, symTime, tmp8759)

tmp8761 := GCons(__e, tmp8740, tmp8760)

tmp8762 := GCons(__e, symFinish, tmp8761)

tmp8763 := GCons(__e, V7280, tmp8762)

tmp8764 := GCons(__e, symResult, tmp8763)

tmp8765 := GCons(__e, tmp8738, tmp8764)

tmp8766 := GCons(__e, symStart, tmp8765)

return GCons(__e, symlet, tmp8766)


panic("unreachable")
})

tmp8767 := Call2(__e, ns2_1set, symshen_4process_1time, tmp8736)


_ = tmp8767

tmp8768 := MakeNative1(func(__e *ControlFlow, V7281 Obj) Obj {
tmp8787 := GConsP(__e, V7281)

var ifres8778 Obj

if True == tmp8787 {
tmp8779 := GTl(__e, V7281)

let__8144 := tmp8779
_ = let__8144

tmp8786 := GConsP(__e, let__8144)

var ifres8780 Obj

if True == tmp8786 {
tmp8781 := GTl(__e, let__8144)

let__8145 := tmp8781
_ = let__8145

tmp8785 := GConsP(__e, let__8145)

var ifres8782 Obj

if True == tmp8785 {
tmp8783 := GTl(__e, let__8145)

tmp8784 := GConsP(__e, tmp8783)

ifres8782 = tmp8784


} else {
ifres8782 = False


}

ifres8780 = ifres8782


} else {
ifres8780 = False


}

ifres8778 = ifres8780


} else {
ifres8778 = False


}

if True == ifres8778 {
tmp8769 := GHd(__e, V7281)

let__8146 := tmp8769
_ = let__8146

tmp8770 := GTl(__e, V7281)

let__8147 := tmp8770
_ = let__8147

tmp8771 := GHd(__e, let__8147)

tmp8772 := GTl(__e, let__8147)

tmp8773 := GCons(__e, let__8146, tmp8772)

tmp8774 := Call1(__e, SymFn(symshen_4process_1assoc), tmp8773)


tmp8775 := GCons(__e, tmp8774, Nil)

tmp8776 := GCons(__e, tmp8771, tmp8775)

return GCons(__e, let__8146, tmp8776)


} else {
return V7281
}


panic("unreachable")
})

tmp8788 := Call2(__e, ns2_1set, symshen_4process_1assoc, tmp8768)


_ = tmp8788

tmp8789 := MakeNative1(func(__e *ControlFlow, V7286 Obj) Obj {
tmp8790 := PrimGuard1(__e, symstr, PrimStr, V7286)

tmp8791 := Call1(__e, SymFn(symshen_4mu_1h), tmp8790)


return PrimGuard1(__e, symintern, PrimIntern, tmp8791)


panic("unreachable")
})

tmp8792 := Call2(__e, ns2_1set, symshen_4make_1uppercase, tmp8789)


_ = tmp8792

tmp8793 := MakeNative1(func(__e *ControlFlow, V7287 Obj) Obj {
tmp8808 := GEq(__e, MakeString(""), V7287)

if True == tmp8808 {
return MakeString("")
} else {
tmp8806 := Call1(__e, SymFn(symshen_4_7string_2), V7287)


if True == tmp8806 {
tmp8794 := Call1(__e, SymFn(symhdstr), V7287)


tmp8795 := PrimGuard1(__e, symstring_1_6n, PrimStringToNumber, tmp8794)

let__8148 := tmp8795
_ = let__8148

let__8149 := GSub(__e, let__8148, MakeInteger(32))
_ = let__8149

tmp8802 := GGe(__e, let__8148, MakeInteger(97))

var ifres8800 Obj

if True == tmp8802 {
ifres8800 = GLe(__e, let__8148, MakeInteger(122))


} else {
ifres8800 = False


}

var ifres8797 Obj

if True == ifres8800 {
tmp8798 := PrimGuard1(__e, symn_1_6string, PrimNumberToString, let__8149)

ifres8797 = tmp8798


} else {
tmp8799 := Call1(__e, SymFn(symhdstr), V7287)


ifres8797 = tmp8799


}

let__8150 := ifres8797
_ = let__8150

tmp8804 := Call1(__e, SymFn(symshen_4mu_1h), PrimGuard1(__e, symtlstr, PrimTailString, V7287))


return TailCall2(__e, SymFn(sym_8s), let__8150, tmp8804)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4mu_1h)
}


}


panic("unreachable")
})

tmp8809 := Call2(__e, ns2_1set, symshen_4mu_1h, tmp8793)


_ = tmp8809

tmp8810 := MakeNative2(func(__e *ControlFlow, V7291, V7292 Obj) Obj {
tmp8811 := GValue(__e, sym_dmacros_d)

tmp8812 := Call3(__e, SymFn(symshen_4update_1assoc), V7291, V7292, tmp8811)


return PrimGuard2(__e, symset, PrimSet, sym_dmacros_d, tmp8812)


panic("unreachable")
})

tmp8813 := Call2(__e, ns2_1set, symshen_4record_1macro, tmp8810)


_ = tmp8813

tmp8814 := MakeNative3(func(__e *ControlFlow, V7302, V7303, V7304 Obj) Obj {
tmp8830 := GEq(__e, Nil, V7304)

if True == tmp8830 {
tmp8815 := GCons(__e, V7302, V7303)

return GCons(__e, tmp8815, Nil)


} else {
tmp8816 := MakeNative0(func(__e *ControlFlow) Obj {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.update-assoc"))
panic("unreachable")
})

let__8151 := tmp8816
_ = let__8151

tmp8828 := GConsP(__e, V7304)

if True == tmp8828 {
tmp8817 := GHd(__e, V7304)

let__8152 := tmp8817
_ = let__8152

tmp8818 := GTl(__e, V7304)

let__8153 := tmp8818
_ = let__8153

tmp8826 := GConsP(__e, let__8152)

var ifres8823 Obj

if True == tmp8826 {
tmp8824 := GHd(__e, let__8152)

tmp8825 := GEq(__e, V7302, tmp8824)

ifres8823 = tmp8825


} else {
ifres8823 = False


}

if True == ifres8823 {
tmp8819 := GHd(__e, let__8152)

tmp8820 := GCons(__e, tmp8819, V7303)

return GCons(__e, tmp8820, let__8153)


} else {
tmp8821 := Call3(__e, SymFn(symshen_4update_1assoc), V7302, V7303, let__8153)


return GCons(__e, let__8152, tmp8821)


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8151)
}


}


panic("unreachable")
})

tmp8831 := Call2(__e, ns2_1set, symshen_4update_1assoc, tmp8814)


_ = tmp8831

tmp8832 := MakeNative0(func(__e *ControlFlow) Obj {
tmp8840 := Call0(__e, SymFn(symstinput))


tmp8841 := Call1(__e, SymFn(symchar_1stream_2), tmp8840)


if True == tmp8841 {
tmp8833 := GCons(__e, symstinput, Nil)

tmp8834 := GCons(__e, tmp8833, Nil)

tmp8835 := GCons(__e, symread_1unit_1string, tmp8834)

tmp8836 := GCons(__e, tmp8835, Nil)

return GCons(__e, symstring_1_6n, tmp8836)


} else {
tmp8837 := GCons(__e, symstinput, Nil)

tmp8838 := GCons(__e, tmp8837, Nil)

return GCons(__e, symread_1byte, tmp8838)


}


panic("unreachable")
})

tmp8842 := Call2(__e, ns2_1set, symshen_4process_1read_1byte, tmp8832)


_ = tmp8842

tmp8843 := MakeNative1(func(__e *ControlFlow, V7308 Obj) Obj {
tmp8844 := GCons(__e, symshen_4prolog_1vector, Nil)

let__8154 := tmp8844
_ = let__8154

tmp8845 := GCons(__e, MakeInteger(0), Nil)

tmp8846 := GCons(__e, symvector, tmp8845)

tmp8847 := GCons(__e, tmp8846, Nil)

tmp8848 := GCons(__e, MakeInteger(0), tmp8847)

tmp8849 := GCons(__e, True, tmp8848)

tmp8850 := GCons(__e, sym_8v, tmp8849)

let__8155 := tmp8850
_ = let__8155

let__8156 := MakeInteger(0)
_ = let__8156

tmp8851 := GCons(__e, True, Nil)

tmp8852 := GCons(__e, symfreeze, tmp8851)

let__8157 := tmp8852
_ = let__8157

tmp8853 := MakeNative1(func(__e *ControlFlow, Z7314 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4_5body_6), Z7314)
panic("unreachable")
})

tmp8854 := Call2(__e, SymFn(symcompile), tmp8853, V7308)


let__8158 := tmp8854
_ = let__8158

tmp8855 := Call1(__e, SymFn(symshen_4received), V7308)


let__8159 := tmp8855
_ = let__8159

tmp8856 := Call1(__e, SymFn(symgensym), symV)


let__8160 := tmp8856
_ = let__8160

tmp8857 := Call1(__e, SymFn(symgensym), symL)


let__8161 := tmp8857
_ = let__8161

tmp8858 := Call1(__e, SymFn(symgensym), symK)


let__8162 := tmp8858
_ = let__8162

tmp8859 := Call1(__e, SymFn(symgensym), symC)


let__8163 := tmp8859
_ = let__8163

tmp8860 := Call6(__e, SymFn(symshen_4continue), let__8159, let__8158, let__8160, let__8161, let__8162, let__8163)


tmp8861 := GCons(__e, tmp8860, Nil)

tmp8862 := GCons(__e, let__8163, tmp8861)

tmp8863 := GCons(__e, symlambda, tmp8862)

tmp8864 := GCons(__e, tmp8863, Nil)

tmp8865 := GCons(__e, let__8162, tmp8864)

tmp8866 := GCons(__e, symlambda, tmp8865)

tmp8867 := GCons(__e, tmp8866, Nil)

tmp8868 := GCons(__e, let__8161, tmp8867)

tmp8869 := GCons(__e, symlambda, tmp8868)

tmp8870 := GCons(__e, tmp8869, Nil)

tmp8871 := GCons(__e, let__8160, tmp8870)

tmp8872 := GCons(__e, symlambda, tmp8871)

let__8164 := tmp8872
_ = let__8164

tmp8873 := GCons(__e, let__8157, Nil)

tmp8874 := GCons(__e, let__8156, tmp8873)

tmp8875 := GCons(__e, let__8155, tmp8874)

tmp8876 := GCons(__e, let__8154, tmp8875)

return GCons(__e, let__8164, tmp8876)


panic("unreachable")
})

tmp8877 := Call2(__e, ns2_1set, symshen_4call_1prolog, tmp8843)


_ = tmp8877

tmp8878 := MakeNative1(func(__e *ControlFlow, V7323 Obj) Obj {
tmp8879 := MakeNative0(func(__e *ControlFlow) Obj {
return Nil
panic("unreachable")
})

let__8165 := tmp8879
_ = let__8165

tmp8892 := GConsP(__e, V7323)

if True == tmp8892 {
tmp8880 := GHd(__e, V7323)

let__8166 := tmp8880
_ = let__8166

tmp8881 := GTl(__e, V7323)

let__8167 := tmp8881
_ = let__8167

tmp8890 := GEq(__e, symreceive, let__8166)

var ifres8885 Obj

if True == tmp8890 {
tmp8889 := GConsP(__e, let__8167)

var ifres8886 Obj

if True == tmp8889 {
tmp8887 := GTl(__e, let__8167)

tmp8888 := GEq(__e, Nil, tmp8887)

ifres8886 = tmp8888


} else {
ifres8886 = False


}

ifres8885 = ifres8886


} else {
ifres8885 = False


}

if True == ifres8885 {
return let__8167
} else {
tmp8882 := Call1(__e, SymFn(symshen_4received), let__8166)


tmp8883 := Call1(__e, SymFn(symshen_4received), let__8167)


return TailCall2(__e, SymFn(symunion), tmp8882, tmp8883)


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8165)
}


panic("unreachable")
})

tmp8893 := Call2(__e, ns2_1set, symshen_4received, tmp8878)


_ = tmp8893

tmp8894 := MakeNative0(func(__e *ControlFlow) Obj {
tmp8895 := GValue(__e, symshen_4_dprolog_1memory_d)

tmp8896 := PrimGuard1(__e, symabsvector, PrimAbsvector, tmp8895)

let__8168 := tmp8896
_ = let__8168

tmp8897 := GVecSet(__e, let__8168, MakeInteger(0), symshen_4print_1prolog_1vector)

let__8169 := tmp8897
_ = let__8169

tmp8898 := GVecSet(__e, let__8168, MakeInteger(1), MakeInteger(2))

let__8170 := tmp8898
_ = let__8170

return let__8170


panic("unreachable")
})

tmp8899 := Call2(__e, ns2_1set, symshen_4prolog_1vector, tmp8894)


_ = tmp8899

tmp8900 := MakeNative1(func(__e *ControlFlow, V7330 Obj) Obj {
return V7330
panic("unreachable")
})

tmp8901 := Call2(__e, ns2_1set, symreceive, tmp8900)


_ = tmp8901

tmp8902 := MakeNative1(func(__e *ControlFlow, V7331 Obj) Obj {
tmp8903 := MakeNative0(func(__e *ControlFlow) Obj {
return V7331
panic("unreachable")
})

let__8171 := tmp8903
_ = let__8171

tmp8918 := GConsP(__e, V7331)

if True == tmp8918 {
tmp8904 := GHd(__e, V7331)

let__8172 := tmp8904
_ = let__8172

tmp8905 := GTl(__e, V7331)

let__8173 := tmp8905
_ = let__8173

tmp8916 := GEq(__e, symbar_b, let__8172)

var ifres8911 Obj

if True == tmp8916 {
tmp8915 := GConsP(__e, let__8173)

var ifres8912 Obj

if True == tmp8915 {
tmp8913 := GTl(__e, let__8173)

tmp8914 := GEq(__e, Nil, tmp8913)

ifres8912 = tmp8914


} else {
ifres8912 = False


}

ifres8911 = ifres8912


} else {
ifres8911 = False


}

if True == ifres8911 {
return GHd(__e, let__8173)
} else {
tmp8906 := Call1(__e, SymFn(symshen_4rcons__form), let__8172)


tmp8907 := Call1(__e, SymFn(symshen_4rcons__form), let__8173)


tmp8908 := GCons(__e, tmp8907, Nil)

tmp8909 := GCons(__e, tmp8906, tmp8908)

return GCons(__e, symcons, tmp8909)


}


} else {
return TailCall1(__e, SymFn(symthaw), let__8171)
}


panic("unreachable")
})

tmp8919 := Call2(__e, ns2_1set, symshen_4rcons__form, tmp8902)


_ = tmp8919

tmp8920 := MakeNative1(func(__e *ControlFlow, V7335 Obj) Obj {
tmp8927 := GConsP(__e, V7335)

if True == tmp8927 {
tmp8921 := GHd(__e, V7335)

tmp8922 := GTl(__e, V7335)

tmp8923 := Call1(__e, SymFn(symshen_4tuple_1up), tmp8922)


tmp8924 := GCons(__e, tmp8923, Nil)

tmp8925 := GCons(__e, tmp8921, tmp8924)

return GCons(__e, sym_8p, tmp8925)


} else {
return V7335
}


panic("unreachable")
})

tmp8928 := Call2(__e, ns2_1set, symshen_4tuple_1up, tmp8920)


_ = tmp8928

tmp8929 := MakeNative1(func(__e *ControlFlow, V7336 Obj) Obj {
tmp8930 := GValue(__e, sym_dmacros_d)

tmp8931 := Call2(__e, SymFn(symassoc), V7336, tmp8930)


tmp8932 := GValue(__e, sym_dmacros_d)

tmp8933 := Call2(__e, SymFn(symremove), tmp8931, tmp8932)


tmp8934 := PrimGuard2(__e, symset, PrimSet, sym_dmacros_d, tmp8933)

_ = tmp8934

return V7336


panic("unreachable")
})

return TailCall2(__e, ns2_1set, symundefmacro, tmp8929)




panic("unreachable")
})

