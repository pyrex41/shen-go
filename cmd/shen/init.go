//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var InitMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp18106 := MakeNative0(func(__e *ControlFlow) Obj {
tmp18107 := PrimGuard2(__e, symset, PrimSet, symshen_4_dhistory_d, Nil)

_ = tmp18107

tmp18108 := PrimGuard2(__e, symset, PrimSet, symshen_4_dtc_d, False)

_ = tmp18108

tmp18109 := Call1(__e, SymFn(symshen_4dict), MakeInteger(20000))


tmp18110 := PrimGuard2(__e, symset, PrimSet, sym_dproperty_1vector_d, tmp18109)

_ = tmp18110

tmp18111 := MakeNative1(func(__e *ControlFlow, X Obj) Obj {
return TailCall1(__e, SymFn(symshen_4macros), X)
panic("unreachable")
})

tmp18112 := GCons(__e, symshen_4macros, tmp18111)

tmp18113 := GCons(__e, tmp18112, Nil)

tmp18114 := PrimGuard2(__e, symset, PrimSet, sym_dmacros_d, tmp18113)

_ = tmp18114

tmp18115 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsource_1form_1handlers_d, Nil)

_ = tmp18115

tmp18116 := PrimGuard2(__e, symset, PrimSet, symshen_4_dgensym_d, MakeInteger(0))

_ = tmp18116

tmp18117 := PrimGuard2(__e, symset, PrimSet, symshen_4_dtracking_d, Nil)

_ = tmp18117

tmp18118 := PrimGuard2(__e, symset, PrimSet, symshen_4_dprofiled_d, Nil)

_ = tmp18118

tmp18119 := GCons(__e, symtype, Nil)

tmp18120 := GCons(__e, symshen_4input_1h_7, tmp18119)

tmp18121 := GCons(__e, symopen, tmp18120)

tmp18122 := GCons(__e, symset, tmp18121)

tmp18123 := GCons(__e, symwhere, tmp18122)

tmp18124 := GCons(__e, symlet, tmp18123)

tmp18125 := GCons(__e, symlambda, tmp18124)

tmp18126 := GCons(__e, symcons, tmp18125)

tmp18127 := GCons(__e, sym_8v, tmp18126)

tmp18128 := GCons(__e, sym_8s, tmp18127)

tmp18129 := GCons(__e, sym_8p, tmp18128)

tmp18130 := PrimGuard2(__e, symset, PrimSet, symshen_4_dspecial_d, tmp18129)

_ = tmp18130

tmp18131 := PrimGuard2(__e, symset, PrimSet, symshen_4_dextraspecial_d, Nil)

_ = tmp18131

tmp18132 := PrimGuard2(__e, symset, PrimSet, symshen_4_dspy_d, False)

_ = tmp18132

tmp18133 := PrimGuard2(__e, symset, PrimSet, symshen_4_ddatatypes_d, Nil)

_ = tmp18133

tmp18134 := PrimGuard2(__e, symset, PrimSet, symshen_4_dalldatatypes_d, Nil)

_ = tmp18134

tmp18135 := PrimGuard2(__e, symset, PrimSet, symshen_4_dshen_1type_1theory_1enabled_2_d, True)

_ = tmp18135

tmp18136 := PrimGuard2(__e, symset, PrimSet, symshen_4_dpackage_d, symnull)

_ = tmp18136

tmp18137 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsynonyms_d, Nil)

_ = tmp18137

tmp18138 := PrimGuard2(__e, symset, PrimSet, symshen_4_doccurs_d, True)

_ = tmp18138

tmp18139 := PrimGuard2(__e, symset, PrimSet, symshen_4_dfactorise_2_d, False)

_ = tmp18139

tmp18140 := PrimGuard2(__e, symset, PrimSet, symshen_4_dmaxinferences_d, MakeInteger(1000000))

_ = tmp18140

tmp18141 := PrimGuard2(__e, symset, PrimSet, sym_dmaximum_1print_1sequence_1size_d, MakeInteger(20))

_ = tmp18141

tmp18142 := PrimGuard2(__e, symset, PrimSet, symshen_4_dcall_d, MakeInteger(0))

_ = tmp18142

tmp18143 := PrimGuard2(__e, symset, PrimSet, symshen_4_dinfs_d, MakeInteger(0))

_ = tmp18143

tmp18144 := PrimGuard2(__e, symset, PrimSet, sym_dhush_d, False)

_ = tmp18144

tmp18145 := PrimGuard2(__e, symset, PrimSet, symshen_4_doptimise_d, False)

_ = tmp18145

tmp18146 := PrimGuard2(__e, symset, PrimSet, sym_dversion_d, MakeString("43.7"))

_ = tmp18146

tmp18147 := PrimGuard2(__e, symset, PrimSet, symshen_4_dnames_d, Nil)

_ = tmp18147

tmp18148 := PrimGuard2(__e, symset, PrimSet, symshen_4_dstep_d, False)

_ = tmp18148

tmp18149 := PrimGuard2(__e, symset, PrimSet, symshen_4_dit_d, MakeString(""))

_ = tmp18149

tmp18150 := PrimGuard2(__e, symset, PrimSet, symshen_4_dresidue_d, Nil)

_ = tmp18150

tmp18151 := PrimGuard2(__e, symset, PrimSet, sym_dabsolute_d, Nil)

_ = tmp18151

tmp18152 := PrimGuard2(__e, symset, PrimSet, symshen_4_dprolog_1memory_d, MakeInteger(1000))

_ = tmp18152

tmp18153 := PrimGuard2(__e, symset, PrimSet, symshen_4_dloading_2_d, False)

_ = tmp18153

tmp18154 := PrimGuard2(__e, symset, PrimSet, symshen_4_duserdefs_d, Nil)

_ = tmp18154

tmp18155 := MakeNative1(func(__e *ControlFlow, X Obj) Obj {
return X
panic("unreachable")
})

tmp18156 := PrimGuard2(__e, symset, PrimSet, symshen_4_ddemodulation_1function_d, tmp18155)

_ = tmp18156

tmp18157 := PrimGuard2(__e, symset, PrimSet, symshen_4_dcustom_1pattern_1compiler_d, False)

_ = tmp18157

tmp18158 := PrimGuard2(__e, symset, PrimSet, symshen_4_dcustom_1pattern_1reducer_d, False)

_ = tmp18158

tmp18161 := Call1(__e, SymFn(symbound_2), sym_dhome_1directory_d)


tmp18162 := GNot(__e, tmp18161)

var ifres18159 Obj

if True == tmp18162 {
tmp18160 := PrimGuard2(__e, symset, PrimSet, sym_dhome_1directory_d, MakeString(""))

ifres18159 = tmp18160


} else {
ifres18159 = symshen_4skip


}

_ = ifres18159

tmp18166 := Call1(__e, SymFn(symbound_2), sym_dsterror_d)


tmp18167 := GNot(__e, tmp18166)

var ifres18163 Obj

if True == tmp18167 {
tmp18164 := GValue(__e, sym_dstoutput_d)

tmp18165 := PrimGuard2(__e, symset, PrimSet, sym_dsterror_d, tmp18164)

ifres18163 = tmp18165


} else {
ifres18163 = symshen_4skip


}

_ = ifres18163

tmp18168 := Call1(__e, SymFn(symprolog_1memory), MakeInteger(10000))


_ = tmp18168

tmp18169 := PrimGuard2(__e, symset, PrimSet, symshen_4_dloading_2_d, False)

_ = tmp18169

tmp18170 := GCons(__e, MakeInteger(2), Nil)

tmp18171 := GCons(__e, sym_8s, tmp18170)

tmp18172 := GCons(__e, MakeInteger(2), tmp18171)

tmp18173 := GCons(__e, sym_8v, tmp18172)

tmp18174 := GCons(__e, MakeInteger(2), tmp18173)

tmp18175 := GCons(__e, sym_8p, tmp18174)

tmp18176 := GCons(__e, MakeInteger(1), tmp18175)

tmp18177 := GCons(__e, sym_5_b_6, tmp18176)

tmp18178 := GCons(__e, MakeInteger(1), tmp18177)

tmp18179 := GCons(__e, sym_5end_6, tmp18178)

tmp18180 := GCons(__e, MakeInteger(1), tmp18179)

tmp18181 := GCons(__e, sym_5e_6, tmp18180)

tmp18182 := GCons(__e, MakeInteger(2), tmp18181)

tmp18183 := GCons(__e, sym_a_a, tmp18182)

tmp18184 := GCons(__e, MakeInteger(2), tmp18183)

tmp18185 := GCons(__e, sym_1, tmp18184)

tmp18186 := GCons(__e, MakeInteger(2), tmp18185)

tmp18187 := GCons(__e, sym_c, tmp18186)

tmp18188 := GCons(__e, MakeInteger(2), tmp18187)

tmp18189 := GCons(__e, sym_d, tmp18188)

tmp18190 := GCons(__e, MakeInteger(2), tmp18189)

tmp18191 := GCons(__e, sym_7, tmp18190)

tmp18192 := GCons(__e, MakeInteger(1), tmp18191)

tmp18193 := GCons(__e, symy_1or_1n_2, tmp18192)

tmp18194 := GCons(__e, MakeInteger(2), tmp18193)

tmp18195 := GCons(__e, symwrite_1to_1file, tmp18194)

tmp18196 := GCons(__e, MakeInteger(2), tmp18195)

tmp18197 := GCons(__e, symwrite_1string, tmp18196)

tmp18198 := GCons(__e, MakeInteger(2), tmp18197)

tmp18199 := GCons(__e, symwrite_1byte, tmp18198)

tmp18200 := GCons(__e, MakeInteger(5), tmp18199)

tmp18201 := GCons(__e, symwhen, tmp18200)

tmp18202 := GCons(__e, MakeInteger(0), tmp18201)

tmp18203 := GCons(__e, symversion, tmp18202)

tmp18204 := GCons(__e, MakeInteger(5), tmp18203)

tmp18205 := GCons(__e, symvar_2, tmp18204)

tmp18206 := GCons(__e, MakeInteger(1), tmp18205)

tmp18207 := GCons(__e, symvariable_2, tmp18206)

tmp18208 := GCons(__e, MakeInteger(1), tmp18207)

tmp18209 := GCons(__e, symvalue, tmp18208)

tmp18210 := GCons(__e, MakeInteger(3), tmp18209)

tmp18211 := GCons(__e, symvector_1_6, tmp18210)

tmp18212 := GCons(__e, MakeInteger(1), tmp18211)

tmp18213 := GCons(__e, symvector_2, tmp18212)

tmp18214 := GCons(__e, MakeInteger(1), tmp18213)

tmp18215 := GCons(__e, symvector, tmp18214)

tmp18216 := GCons(__e, MakeInteger(0), tmp18215)

tmp18217 := GCons(__e, symuserdefs, tmp18216)

tmp18218 := GCons(__e, MakeInteger(2), tmp18217)

tmp18219 := GCons(__e, symupdate_1lambda_1table, tmp18218)

tmp18220 := GCons(__e, MakeInteger(1), tmp18219)

tmp18221 := GCons(__e, symundefmacro, tmp18220)

tmp18222 := GCons(__e, MakeInteger(1), tmp18221)

tmp18223 := GCons(__e, symuntrack, tmp18222)

tmp18224 := GCons(__e, MakeInteger(2), tmp18223)

tmp18225 := GCons(__e, symunion, tmp18224)

tmp18226 := GCons(__e, MakeInteger(1), tmp18225)

tmp18227 := GCons(__e, symunprofile, tmp18226)

tmp18228 := GCons(__e, MakeInteger(3), tmp18227)

tmp18229 := GCons(__e, symunput, tmp18228)

tmp18230 := GCons(__e, MakeInteger(1), tmp18229)

tmp18231 := GCons(__e, symundefmacro, tmp18230)

tmp18232 := GCons(__e, MakeInteger(1), tmp18231)

tmp18233 := GCons(__e, symunabsolute, tmp18232)

tmp18234 := GCons(__e, MakeInteger(5), tmp18233)

tmp18235 := GCons(__e, symreturn, tmp18234)

tmp18236 := GCons(__e, MakeInteger(2), tmp18235)

tmp18237 := GCons(__e, symtype, tmp18236)

tmp18238 := GCons(__e, MakeInteger(1), tmp18237)

tmp18239 := GCons(__e, symtuple_2, tmp18238)

tmp18240 := GCons(__e, MakeInteger(2), tmp18239)

tmp18241 := GCons(__e, symtrap_1error, tmp18240)

tmp18242 := GCons(__e, MakeInteger(0), tmp18241)

tmp18243 := GCons(__e, symtracked, tmp18242)

tmp18244 := GCons(__e, MakeInteger(1), tmp18243)

tmp18245 := GCons(__e, symtrack, tmp18244)

tmp18246 := GCons(__e, MakeInteger(1), tmp18245)

tmp18247 := GCons(__e, symtlstr, tmp18246)

tmp18248 := GCons(__e, MakeInteger(1), tmp18247)

tmp18249 := GCons(__e, symthaw, tmp18248)

tmp18250 := GCons(__e, MakeInteger(0), tmp18249)

tmp18251 := GCons(__e, symtc_2, tmp18250)

tmp18252 := GCons(__e, MakeInteger(1), tmp18251)

tmp18253 := GCons(__e, symtc, tmp18252)

tmp18254 := GCons(__e, MakeInteger(1), tmp18253)

tmp18255 := GCons(__e, symtl, tmp18254)

tmp18256 := GCons(__e, MakeInteger(1), tmp18255)

tmp18257 := GCons(__e, symtail, tmp18256)

tmp18258 := GCons(__e, MakeInteger(1), tmp18257)

tmp18259 := GCons(__e, symsystemf, tmp18258)

tmp18260 := GCons(__e, MakeInteger(1), tmp18259)

tmp18261 := GCons(__e, symsymbol_2, tmp18260)

tmp18262 := GCons(__e, MakeInteger(1), tmp18261)

tmp18263 := GCons(__e, symsum, tmp18262)

tmp18264 := GCons(__e, MakeInteger(3), tmp18263)

tmp18265 := GCons(__e, symsubst, tmp18264)

tmp18266 := GCons(__e, MakeInteger(1), tmp18265)

tmp18267 := GCons(__e, symstring_2, tmp18266)

tmp18268 := GCons(__e, MakeInteger(1), tmp18267)

tmp18269 := GCons(__e, symstring_1_6symbol, tmp18268)

tmp18270 := GCons(__e, MakeInteger(1), tmp18269)

tmp18271 := GCons(__e, symstring_1_6n, tmp18270)

tmp18272 := GCons(__e, MakeInteger(1), tmp18271)

tmp18273 := GCons(__e, symstr, tmp18272)

tmp18274 := GCons(__e, MakeInteger(0), tmp18273)

tmp18275 := GCons(__e, symstoutput, tmp18274)

tmp18276 := GCons(__e, MakeInteger(0), tmp18275)

tmp18277 := GCons(__e, symstinput, tmp18276)

tmp18278 := GCons(__e, MakeInteger(0), tmp18277)

tmp18279 := GCons(__e, symstep_2, tmp18278)

tmp18280 := GCons(__e, MakeInteger(1), tmp18279)

tmp18281 := GCons(__e, symstep, tmp18280)

tmp18282 := GCons(__e, MakeInteger(0), tmp18281)

tmp18283 := GCons(__e, symspy_2, tmp18282)

tmp18284 := GCons(__e, MakeInteger(1), tmp18283)

tmp18285 := GCons(__e, symspy, tmp18284)

tmp18286 := GCons(__e, MakeInteger(2), tmp18285)

tmp18287 := GCons(__e, symspecialise, tmp18286)

tmp18288 := GCons(__e, MakeInteger(1), tmp18287)

tmp18289 := GCons(__e, symsnd, tmp18288)

tmp18290 := GCons(__e, MakeInteger(1), tmp18289)

tmp18291 := GCons(__e, symsimple_1error, tmp18290)

tmp18292 := GCons(__e, MakeInteger(2), tmp18291)

tmp18293 := GCons(__e, symset, tmp18292)

tmp18294 := GCons(__e, MakeInteger(1), tmp18293)

tmp18295 := GCons(__e, symreverse, tmp18294)

tmp18296 := GCons(__e, MakeInteger(2), tmp18295)

tmp18297 := GCons(__e, symremove, tmp18296)

tmp18298 := GCons(__e, MakeInteger(1), tmp18297)

tmp18299 := GCons(__e, symshen_4unregister_1source_1form, tmp18298)

tmp18300 := GCons(__e, MakeInteger(2), tmp18299)

tmp18301 := GCons(__e, symshen_4register_1source_1form, tmp18300)

tmp18302 := GCons(__e, MakeInteger(0), tmp18301)

tmp18303 := GCons(__e, symrelease, tmp18302)

tmp18304 := GCons(__e, MakeInteger(1), tmp18303)

tmp18305 := GCons(__e, symreceive, tmp18304)

tmp18306 := GCons(__e, MakeInteger(1), tmp18305)

tmp18307 := GCons(__e, symread_1unit_1string, tmp18306)

tmp18308 := GCons(__e, MakeInteger(1), tmp18307)

tmp18309 := GCons(__e, symread_1from_1string_1unprocessed, tmp18308)

tmp18310 := GCons(__e, MakeInteger(1), tmp18309)

tmp18311 := GCons(__e, symread_1from_1string, tmp18310)

tmp18312 := GCons(__e, MakeInteger(1), tmp18311)

tmp18313 := GCons(__e, symread_1byte, tmp18312)

tmp18314 := GCons(__e, MakeInteger(1), tmp18313)

tmp18315 := GCons(__e, symread, tmp18314)

tmp18316 := GCons(__e, MakeInteger(1), tmp18315)

tmp18317 := GCons(__e, symread_1file, tmp18316)

tmp18318 := GCons(__e, MakeInteger(1), tmp18317)

tmp18319 := GCons(__e, symread_1file_1as_1bytelist, tmp18318)

tmp18320 := GCons(__e, MakeInteger(1), tmp18319)

tmp18321 := GCons(__e, symread_1file_1as_1string, tmp18320)

tmp18322 := GCons(__e, MakeInteger(4), tmp18321)

tmp18323 := GCons(__e, symput, tmp18322)

tmp18324 := GCons(__e, MakeInteger(1), tmp18323)

tmp18325 := GCons(__e, symprotect, tmp18324)

tmp18326 := GCons(__e, MakeInteger(1), tmp18325)

tmp18327 := GCons(__e, sympreclude_1all_1but, tmp18326)

tmp18328 := GCons(__e, MakeInteger(1), tmp18327)

tmp18329 := GCons(__e, sympreclude, tmp18328)

tmp18330 := GCons(__e, MakeInteger(1), tmp18329)

tmp18331 := GCons(__e, symps, tmp18330)

tmp18332 := GCons(__e, MakeInteger(2), tmp18331)

tmp18333 := GCons(__e, sympr, tmp18332)

tmp18334 := GCons(__e, MakeInteger(1), tmp18333)

tmp18335 := GCons(__e, symprofile_1results, tmp18334)

tmp18336 := GCons(__e, MakeInteger(1), tmp18335)

tmp18337 := GCons(__e, symprolog_1memory, tmp18336)

tmp18338 := GCons(__e, MakeInteger(1), tmp18337)

tmp18339 := GCons(__e, symshen_4printF, tmp18338)

tmp18340 := GCons(__e, MakeInteger(1), tmp18339)

tmp18341 := GCons(__e, symshen_4print_1freshterm, tmp18340)

tmp18342 := GCons(__e, MakeInteger(1), tmp18341)

tmp18343 := GCons(__e, symshen_4print_1prolog_1vector, tmp18342)

tmp18344 := GCons(__e, MakeInteger(1), tmp18343)

tmp18345 := GCons(__e, symprofile, tmp18344)

tmp18346 := GCons(__e, MakeInteger(1), tmp18345)

tmp18347 := GCons(__e, symprint, tmp18346)

tmp18348 := GCons(__e, MakeInteger(1), tmp18347)

tmp18349 := GCons(__e, sympreclude_1all_1but, tmp18348)

tmp18350 := GCons(__e, MakeInteger(2), tmp18349)

tmp18351 := GCons(__e, sympos, tmp18350)

tmp18352 := GCons(__e, MakeInteger(0), tmp18351)

tmp18353 := GCons(__e, symporters, tmp18352)

tmp18354 := GCons(__e, MakeInteger(0), tmp18353)

tmp18355 := GCons(__e, symport, tmp18354)

tmp18356 := GCons(__e, MakeInteger(1), tmp18355)

tmp18357 := GCons(__e, sympackage_2, tmp18356)

tmp18358 := GCons(__e, MakeInteger(3), tmp18357)

tmp18359 := GCons(__e, sympackage, tmp18358)

tmp18360 := GCons(__e, MakeInteger(0), tmp18359)

tmp18361 := GCons(__e, symos, tmp18360)

tmp18362 := GCons(__e, MakeInteger(2), tmp18361)

tmp18363 := GCons(__e, symor, tmp18362)

tmp18364 := GCons(__e, MakeInteger(0), tmp18363)

tmp18365 := GCons(__e, symoptimise_2, tmp18364)

tmp18366 := GCons(__e, MakeInteger(1), tmp18365)

tmp18367 := GCons(__e, symoptimise, tmp18366)

tmp18368 := GCons(__e, MakeInteger(2), tmp18367)

tmp18369 := GCons(__e, symopen, tmp18368)

tmp18370 := GCons(__e, MakeInteger(1), tmp18369)

tmp18371 := GCons(__e, symoccurs_1check, tmp18370)

tmp18372 := GCons(__e, MakeInteger(0), tmp18371)

tmp18373 := GCons(__e, symoccurs_2, tmp18372)

tmp18374 := GCons(__e, MakeInteger(2), tmp18373)

tmp18375 := GCons(__e, symoccurrences, tmp18374)

tmp18376 := GCons(__e, MakeInteger(1), tmp18375)

tmp18377 := GCons(__e, symoccurs_1check, tmp18376)

tmp18378 := GCons(__e, MakeInteger(1), tmp18377)

tmp18379 := GCons(__e, symnumber_2, tmp18378)

tmp18380 := GCons(__e, MakeInteger(1), tmp18379)

tmp18381 := GCons(__e, symn_1_6string, tmp18380)

tmp18382 := GCons(__e, MakeInteger(2), tmp18381)

tmp18383 := GCons(__e, symnth, tmp18382)

tmp18384 := GCons(__e, MakeInteger(1), tmp18383)

tmp18385 := GCons(__e, symnot, tmp18384)

tmp18386 := GCons(__e, MakeInteger(1), tmp18385)

tmp18387 := GCons(__e, symnl, tmp18386)

tmp18388 := GCons(__e, MakeInteger(1), tmp18387)

tmp18389 := GCons(__e, symmaxinferences, tmp18388)

tmp18390 := GCons(__e, MakeInteger(2), tmp18389)

tmp18391 := GCons(__e, symmapcan, tmp18390)

tmp18392 := GCons(__e, MakeInteger(2), tmp18391)

tmp18393 := GCons(__e, symmap, tmp18392)

tmp18394 := GCons(__e, MakeInteger(1), tmp18393)

tmp18395 := GCons(__e, symmacroexpand, tmp18394)

tmp18396 := GCons(__e, MakeInteger(1), tmp18395)

tmp18397 := GCons(__e, symvector, tmp18396)

tmp18398 := GCons(__e, MakeInteger(2), tmp18397)

tmp18399 := GCons(__e, sym_5_a, tmp18398)

tmp18400 := GCons(__e, MakeInteger(2), tmp18399)

tmp18401 := GCons(__e, sym_5, tmp18400)

tmp18402 := GCons(__e, MakeInteger(1), tmp18401)

tmp18403 := GCons(__e, symload, tmp18402)

tmp18404 := GCons(__e, MakeInteger(1), tmp18403)

tmp18405 := GCons(__e, symlist, tmp18404)

tmp18406 := GCons(__e, MakeInteger(1), tmp18405)

tmp18407 := GCons(__e, symlineread, tmp18406)

tmp18408 := GCons(__e, MakeInteger(1), tmp18407)

tmp18409 := GCons(__e, symlimit, tmp18408)

tmp18410 := GCons(__e, MakeInteger(1), tmp18409)

tmp18411 := GCons(__e, symlength, tmp18410)

tmp18412 := GCons(__e, MakeInteger(0), tmp18411)

tmp18413 := GCons(__e, symlanguage, tmp18412)

tmp18414 := GCons(__e, MakeInteger(6), tmp18413)

tmp18415 := GCons(__e, symis_b, tmp18414)

tmp18416 := GCons(__e, MakeInteger(6), tmp18415)

tmp18417 := GCons(__e, symis, tmp18416)

tmp18418 := GCons(__e, MakeInteger(0), tmp18417)

tmp18419 := GCons(__e, symit, tmp18418)

tmp18420 := GCons(__e, MakeInteger(1), tmp18419)

tmp18421 := GCons(__e, syminternal, tmp18420)

tmp18422 := GCons(__e, MakeInteger(2), tmp18421)

tmp18423 := GCons(__e, symintersection, tmp18422)

tmp18424 := GCons(__e, MakeInteger(1), tmp18423)

tmp18425 := GCons(__e, syminclude_1all_1but, tmp18424)

tmp18426 := GCons(__e, MakeInteger(0), tmp18425)

tmp18427 := GCons(__e, symimplementation, tmp18426)

tmp18428 := GCons(__e, MakeInteger(2), tmp18427)

tmp18429 := GCons(__e, syminput_7, tmp18428)

tmp18430 := GCons(__e, MakeInteger(1), tmp18429)

tmp18431 := GCons(__e, syminput, tmp18430)

tmp18432 := GCons(__e, MakeInteger(0), tmp18431)

tmp18433 := GCons(__e, syminferences, tmp18432)

tmp18434 := GCons(__e, MakeInteger(1), tmp18433)

tmp18435 := GCons(__e, symintern, tmp18434)

tmp18436 := GCons(__e, MakeInteger(1), tmp18435)

tmp18437 := GCons(__e, syminternal, tmp18436)

tmp18438 := GCons(__e, MakeInteger(1), tmp18437)

tmp18439 := GCons(__e, syminteger_2, tmp18438)

tmp18440 := GCons(__e, MakeInteger(1), tmp18439)

tmp18441 := GCons(__e, symin_1package, tmp18440)

tmp18442 := GCons(__e, MakeInteger(0), tmp18441)

tmp18443 := GCons(__e, symincluded, tmp18442)

tmp18444 := GCons(__e, MakeInteger(1), tmp18443)

tmp18445 := GCons(__e, syminclude, tmp18444)

tmp18446 := GCons(__e, MakeInteger(3), tmp18445)

tmp18447 := GCons(__e, symif, tmp18446)

tmp18448 := GCons(__e, MakeInteger(1), tmp18447)

tmp18449 := GCons(__e, symhush, tmp18448)

tmp18450 := GCons(__e, MakeInteger(0), tmp18449)

tmp18451 := GCons(__e, symhush_2, tmp18450)

tmp18452 := GCons(__e, MakeInteger(1), tmp18451)

tmp18453 := GCons(__e, symhead, tmp18452)

tmp18454 := GCons(__e, MakeInteger(1), tmp18453)

tmp18455 := GCons(__e, symhdstr, tmp18454)

tmp18456 := GCons(__e, MakeInteger(1), tmp18455)

tmp18457 := GCons(__e, symhdv, tmp18456)

tmp18458 := GCons(__e, MakeInteger(1), tmp18457)

tmp18459 := GCons(__e, symhd, tmp18458)

tmp18460 := GCons(__e, MakeInteger(2), tmp18459)

tmp18461 := GCons(__e, symhash, tmp18460)

tmp18462 := GCons(__e, MakeInteger(2), tmp18461)

tmp18463 := GCons(__e, sym_a, tmp18462)

tmp18464 := GCons(__e, MakeInteger(2), tmp18463)

tmp18465 := GCons(__e, sym_6_a, tmp18464)

tmp18466 := GCons(__e, MakeInteger(2), tmp18465)

tmp18467 := GCons(__e, sym_6, tmp18466)

tmp18468 := GCons(__e, MakeInteger(2), tmp18467)

tmp18469 := GCons(__e, sym_5_1vector, tmp18468)

tmp18470 := GCons(__e, MakeInteger(2), tmp18469)

tmp18471 := GCons(__e, sym_5_1address, tmp18470)

tmp18472 := GCons(__e, MakeInteger(3), tmp18471)

tmp18473 := GCons(__e, symaddress_1_6, tmp18472)

tmp18474 := GCons(__e, MakeInteger(1), tmp18473)

tmp18475 := GCons(__e, symget_1time, tmp18474)

tmp18476 := GCons(__e, MakeInteger(3), tmp18475)

tmp18477 := GCons(__e, symget, tmp18476)

tmp18478 := GCons(__e, MakeInteger(1), tmp18477)

tmp18479 := GCons(__e, symgensym, tmp18478)

tmp18480 := GCons(__e, MakeInteger(1), tmp18479)

tmp18481 := GCons(__e, symfunction, tmp18480)

tmp18482 := GCons(__e, MakeInteger(1), tmp18481)

tmp18483 := GCons(__e, symfn, tmp18482)

tmp18484 := GCons(__e, MakeInteger(1), tmp18483)

tmp18485 := GCons(__e, symfst, tmp18484)

tmp18486 := GCons(__e, MakeInteger(0), tmp18485)

tmp18487 := GCons(__e, symfresh, tmp18486)

tmp18488 := GCons(__e, MakeInteger(1), tmp18487)

tmp18489 := GCons(__e, symfreeze, tmp18488)

tmp18490 := GCons(__e, MakeInteger(5), tmp18489)

tmp18491 := GCons(__e, symfork, tmp18490)

tmp18492 := GCons(__e, MakeInteger(1), tmp18491)

tmp18493 := GCons(__e, symforeign, tmp18492)

tmp18494 := GCons(__e, MakeInteger(7), tmp18493)

tmp18495 := GCons(__e, symfindall, tmp18494)

tmp18496 := GCons(__e, MakeInteger(2), tmp18495)

tmp18497 := GCons(__e, symfix, tmp18496)

tmp18498 := GCons(__e, MakeInteger(0), tmp18497)

tmp18499 := GCons(__e, symfail, tmp18498)

tmp18500 := GCons(__e, MakeInteger(2), tmp18499)

tmp18501 := GCons(__e, symfail_1if, tmp18500)

tmp18502 := GCons(__e, MakeInteger(0), tmp18501)

tmp18503 := GCons(__e, symfactorise_2, tmp18502)

tmp18504 := GCons(__e, MakeInteger(1), tmp18503)

tmp18505 := GCons(__e, symfactorise, tmp18504)

tmp18506 := GCons(__e, MakeInteger(1), tmp18505)

tmp18507 := GCons(__e, symexternal, tmp18506)

tmp18508 := GCons(__e, MakeInteger(1), tmp18507)

tmp18509 := GCons(__e, symexplode, tmp18508)

tmp18510 := GCons(__e, MakeInteger(1), tmp18509)

tmp18511 := GCons(__e, symeval_1kl, tmp18510)

tmp18512 := GCons(__e, MakeInteger(1), tmp18511)

tmp18513 := GCons(__e, symeval, tmp18512)

tmp18514 := GCons(__e, MakeInteger(1), tmp18513)

tmp18515 := GCons(__e, symerror_1to_1string, tmp18514)

tmp18516 := GCons(__e, MakeInteger(1), tmp18515)

tmp18517 := GCons(__e, symexternal, tmp18516)

tmp18518 := GCons(__e, MakeInteger(1), tmp18517)

tmp18519 := GCons(__e, symenable_1type_1theory, tmp18518)

tmp18520 := GCons(__e, MakeInteger(1), tmp18519)

tmp18521 := GCons(__e, symempty_2, tmp18520)

tmp18522 := GCons(__e, MakeInteger(2), tmp18521)

tmp18523 := GCons(__e, symelement_2, tmp18522)

tmp18524 := GCons(__e, MakeInteger(2), tmp18523)

tmp18525 := GCons(__e, symdo, tmp18524)

tmp18526 := GCons(__e, MakeInteger(2), tmp18525)

tmp18527 := GCons(__e, symdifference, tmp18526)

tmp18528 := GCons(__e, MakeInteger(1), tmp18527)

tmp18529 := GCons(__e, symdestroy, tmp18528)

tmp18530 := GCons(__e, MakeInteger(2), tmp18529)

tmp18531 := GCons(__e, symdeclare, tmp18530)

tmp18532 := GCons(__e, MakeInteger(0), tmp18531)

tmp18533 := GCons(__e, symdatatypes, tmp18532)

tmp18534 := GCons(__e, MakeInteger(1), tmp18533)

tmp18535 := GCons(__e, symclose, tmp18534)

tmp18536 := GCons(__e, MakeInteger(2), tmp18535)

tmp18537 := GCons(__e, symcn, tmp18536)

tmp18538 := GCons(__e, MakeInteger(1), tmp18537)

tmp18539 := GCons(__e, symcons_2, tmp18538)

tmp18540 := GCons(__e, MakeInteger(2), tmp18539)

tmp18541 := GCons(__e, symcons, tmp18540)

tmp18542 := GCons(__e, MakeInteger(2), tmp18541)

tmp18543 := GCons(__e, symconcat, tmp18542)

tmp18544 := GCons(__e, MakeInteger(2), tmp18543)

tmp18545 := GCons(__e, symcompile, tmp18544)

tmp18546 := GCons(__e, MakeInteger(1), tmp18545)

tmp18547 := GCons(__e, symchar_1stream_2, tmp18546)

tmp18548 := GCons(__e, MakeInteger(1), tmp18547)

tmp18549 := GCons(__e, symcd, tmp18548)

tmp18550 := GCons(__e, MakeInteger(5), tmp18549)

tmp18551 := GCons(__e, symcall, tmp18550)

tmp18552 := GCons(__e, MakeInteger(6), tmp18551)

tmp18553 := GCons(__e, symbind, tmp18552)

tmp18554 := GCons(__e, MakeInteger(1), tmp18553)

tmp18555 := GCons(__e, symbound_2, tmp18554)

tmp18556 := GCons(__e, MakeInteger(1), tmp18555)

tmp18557 := GCons(__e, symbootstrap, tmp18556)

tmp18558 := GCons(__e, MakeInteger(1), tmp18557)

tmp18559 := GCons(__e, symboolean_2, tmp18558)

tmp18560 := GCons(__e, MakeInteger(1), tmp18559)

tmp18561 := GCons(__e, symatom_2, tmp18560)

tmp18562 := GCons(__e, MakeInteger(2), tmp18561)

tmp18563 := GCons(__e, symassoc, tmp18562)

tmp18564 := GCons(__e, MakeInteger(1), tmp18563)

tmp18565 := GCons(__e, symarity, tmp18564)

tmp18566 := GCons(__e, MakeInteger(2), tmp18565)

tmp18567 := GCons(__e, symappend, tmp18566)

tmp18568 := GCons(__e, MakeInteger(2), tmp18567)

tmp18569 := GCons(__e, symand, tmp18568)

tmp18570 := GCons(__e, MakeInteger(2), tmp18569)

tmp18571 := GCons(__e, symadjoin, tmp18570)

tmp18572 := GCons(__e, MakeInteger(3), tmp18571)

tmp18573 := GCons(__e, symaddress_1_6, tmp18572)

tmp18574 := GCons(__e, MakeInteger(1), tmp18573)

tmp18575 := GCons(__e, symabsvector, tmp18574)

tmp18576 := GCons(__e, MakeInteger(1), tmp18575)

tmp18577 := GCons(__e, symabsvector_2, tmp18576)

tmp18578 := GCons(__e, MakeInteger(1), tmp18577)

tmp18579 := GCons(__e, symabsolute, tmp18578)

tmp18580 := GCons(__e, MakeInteger(0), tmp18579)

tmp18581 := GCons(__e, symabort, tmp18580)

tmp18582 := Call1(__e, SymFn(symshen_4initialise_1arity_1table), tmp18581)


_ = tmp18582

tmp18583 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp18584 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

tmp18585 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":="))

tmp18586 := PrimGuard1(__e, symintern, PrimIntern, MakeString(","))

tmp18587 := Call1(__e, SymFn(symvector), MakeInteger(0))


tmp18588 := PrimGuard1(__e, symintern, PrimIntern, MakeString("bar!"))

tmp18589 := GCons(__e, symabort, Nil)

tmp18590 := GCons(__e, symabsolute, tmp18589)

tmp18591 := GCons(__e, symabsvector, tmp18590)

tmp18592 := GCons(__e, symabsvector_2, tmp18591)

tmp18593 := GCons(__e, symaddress_1_6, tmp18592)

tmp18594 := GCons(__e, sym_5_1address, tmp18593)

tmp18595 := GCons(__e, symadjoin, tmp18594)

tmp18596 := GCons(__e, symand, tmp18595)

tmp18597 := GCons(__e, symappend, tmp18596)

tmp18598 := GCons(__e, symarity, tmp18597)

tmp18599 := GCons(__e, symassoc, tmp18598)

tmp18600 := GCons(__e, symassertz, tmp18599)

tmp18601 := GCons(__e, symasserta, tmp18600)

tmp18602 := GCons(__e, symatom_2, tmp18601)

tmp18603 := GCons(__e, symstep_2, tmp18602)

tmp18604 := GCons(__e, symspy_2, tmp18603)

tmp18605 := GCons(__e, tmp18588, tmp18604)

tmp18606 := GCons(__e, symbootstrap, tmp18605)

tmp18607 := GCons(__e, symboolean, tmp18606)

tmp18608 := GCons(__e, symboolean_2, tmp18607)

tmp18609 := GCons(__e, symbound_2, tmp18608)

tmp18610 := GCons(__e, symbind, tmp18609)

tmp18611 := GCons(__e, symclose, tmp18610)

tmp18612 := GCons(__e, symchar_1stream_2, tmp18611)

tmp18613 := GCons(__e, symcall, tmp18612)

tmp18614 := GCons(__e, symcases, tmp18613)

tmp18615 := GCons(__e, symcd, tmp18614)

tmp18616 := GCons(__e, symcompile, tmp18615)

tmp18617 := GCons(__e, symconcat, tmp18616)

tmp18618 := GCons(__e, symcond, tmp18617)

tmp18619 := GCons(__e, symcons, tmp18618)

tmp18620 := GCons(__e, symcons_2, tmp18619)

tmp18621 := GCons(__e, symcn, tmp18620)

tmp18622 := GCons(__e, symctxt, tmp18621)

tmp18623 := GCons(__e, symdatatypes, tmp18622)

tmp18624 := GCons(__e, symdatatype, tmp18623)

tmp18625 := GCons(__e, symdeclare, tmp18624)

tmp18626 := GCons(__e, symdefprolog, tmp18625)

tmp18627 := GCons(__e, symdefcc, tmp18626)

tmp18628 := GCons(__e, symdefmacro, tmp18627)

tmp18629 := GCons(__e, symdefine, tmp18628)

tmp18630 := GCons(__e, symdefun, tmp18629)

tmp18631 := GCons(__e, symdestroy, tmp18630)

tmp18632 := GCons(__e, symdifference, tmp18631)

tmp18633 := GCons(__e, symdo, tmp18632)

tmp18634 := GCons(__e, symelement_2, tmp18633)

tmp18635 := GCons(__e, symempty_2, tmp18634)

tmp18636 := GCons(__e, symerror, tmp18635)

tmp18637 := GCons(__e, symerror_1to_1string, tmp18636)

tmp18638 := GCons(__e, symeval, tmp18637)

tmp18639 := GCons(__e, symeval_1kl, tmp18638)

tmp18640 := GCons(__e, symexception, tmp18639)

tmp18641 := GCons(__e, symexternal, tmp18640)

tmp18642 := GCons(__e, symexplode, tmp18641)

tmp18643 := GCons(__e, symenable_1type_1theory, tmp18642)

tmp18644 := GCons(__e, False, tmp18643)

tmp18645 := GCons(__e, symfindall, tmp18644)

tmp18646 := GCons(__e, symfactorise_2, tmp18645)

tmp18647 := GCons(__e, symfactorise, tmp18646)

tmp18648 := GCons(__e, symfail_1if, tmp18647)

tmp18649 := GCons(__e, symfail, tmp18648)

tmp18650 := GCons(__e, symfile, tmp18649)

tmp18651 := GCons(__e, symfix, tmp18650)

tmp18652 := GCons(__e, symforeign, tmp18651)

tmp18653 := GCons(__e, symfork, tmp18652)

tmp18654 := GCons(__e, symfresh, tmp18653)

tmp18655 := GCons(__e, symfreeze, tmp18654)

tmp18656 := GCons(__e, symfst, tmp18655)

tmp18657 := GCons(__e, symfunction, tmp18656)

tmp18658 := GCons(__e, symfn, tmp18657)

tmp18659 := GCons(__e, symgensym, tmp18658)

tmp18660 := GCons(__e, symget_1time, tmp18659)

tmp18661 := GCons(__e, symget, tmp18660)

tmp18662 := GCons(__e, symhash, tmp18661)

tmp18663 := GCons(__e, symhdstr, tmp18662)

tmp18664 := GCons(__e, symhdv, tmp18663)

tmp18665 := GCons(__e, symhd, tmp18664)

tmp18666 := GCons(__e, symhead, tmp18665)

tmp18667 := GCons(__e, symhush, tmp18666)

tmp18668 := GCons(__e, symhush_2, tmp18667)

tmp18669 := GCons(__e, symif, tmp18668)

tmp18670 := GCons(__e, symimplementation, tmp18669)

tmp18671 := GCons(__e, syminternal, tmp18670)

tmp18672 := GCons(__e, symin_1package, tmp18671)

tmp18673 := GCons(__e, symin, tmp18672)

tmp18674 := GCons(__e, symis_b, tmp18673)

tmp18675 := GCons(__e, symis, tmp18674)

tmp18676 := GCons(__e, symit, tmp18675)

tmp18677 := GCons(__e, syminclude_1all_1but, tmp18676)

tmp18678 := GCons(__e, syminclude, tmp18677)

tmp18679 := GCons(__e, symincluded, tmp18678)

tmp18680 := GCons(__e, syminline, tmp18679)

tmp18681 := GCons(__e, syminput_7, tmp18680)

tmp18682 := GCons(__e, syminput, tmp18681)

tmp18683 := GCons(__e, syminteger_2, tmp18682)

tmp18684 := GCons(__e, symintern, tmp18683)

tmp18685 := GCons(__e, syminferences, tmp18684)

tmp18686 := GCons(__e, symintersection, tmp18685)

tmp18687 := GCons(__e, symis, tmp18686)

tmp18688 := GCons(__e, symlanguage, tmp18687)

tmp18689 := GCons(__e, symlambda, tmp18688)

tmp18690 := GCons(__e, symlazy, tmp18689)

tmp18691 := GCons(__e, symlet, tmp18690)

tmp18692 := GCons(__e, symlength, tmp18691)

tmp18693 := GCons(__e, symlimit, tmp18692)

tmp18694 := GCons(__e, symlineread, tmp18693)

tmp18695 := GCons(__e, symlist, tmp18694)

tmp18696 := GCons(__e, symloaded, tmp18695)

tmp18697 := GCons(__e, symload, tmp18696)

tmp18698 := GCons(__e, symmake_1string, tmp18697)

tmp18699 := GCons(__e, symmap, tmp18698)

tmp18700 := GCons(__e, symmapcan, tmp18699)

tmp18701 := GCons(__e, symmaxinferences, tmp18700)

tmp18702 := GCons(__e, symmacroexpand, tmp18701)

tmp18703 := GCons(__e, symmode, tmp18702)

tmp18704 := GCons(__e, symnl, tmp18703)

tmp18705 := GCons(__e, symnot, tmp18704)

tmp18706 := GCons(__e, symnth, tmp18705)

tmp18707 := GCons(__e, symnull, tmp18706)

tmp18708 := GCons(__e, symnumber, tmp18707)

tmp18709 := GCons(__e, symnumber_2, tmp18708)

tmp18710 := GCons(__e, symn_1_6string, tmp18709)

tmp18711 := GCons(__e, symoccurs_2, tmp18710)

tmp18712 := GCons(__e, symoccurs_1check, tmp18711)

tmp18713 := GCons(__e, symoccurrences, tmp18712)

tmp18714 := GCons(__e, symopen, tmp18713)

tmp18715 := GCons(__e, symoptimise_2, tmp18714)

tmp18716 := GCons(__e, symoptimise, tmp18715)

tmp18717 := GCons(__e, symor, tmp18716)

tmp18718 := GCons(__e, symos, tmp18717)

tmp18719 := GCons(__e, symout, tmp18718)

tmp18720 := GCons(__e, symoutput, tmp18719)

tmp18721 := GCons(__e, sympackage, tmp18720)

tmp18722 := GCons(__e, symport, tmp18721)

tmp18723 := GCons(__e, symporters, tmp18722)

tmp18724 := GCons(__e, sympos, tmp18723)

tmp18725 := GCons(__e, sympr, tmp18724)

tmp18726 := GCons(__e, symprint, tmp18725)

tmp18727 := GCons(__e, symprolog_1memory, tmp18726)

tmp18728 := GCons(__e, symprofile, tmp18727)

tmp18729 := GCons(__e, symprofile_1results, tmp18728)

tmp18730 := GCons(__e, symprotect, tmp18729)

tmp18731 := GCons(__e, symprolog_2, tmp18730)

tmp18732 := GCons(__e, symps, tmp18731)

tmp18733 := GCons(__e, sympreclude_1all_1but, tmp18732)

tmp18734 := GCons(__e, sympreclude, tmp18733)

tmp18735 := GCons(__e, symput, tmp18734)

tmp18736 := GCons(__e, sympackage_2, tmp18735)

tmp18737 := GCons(__e, symread_1unit_1string, tmp18736)

tmp18738 := GCons(__e, symread_1from_1string_1unprocessed, tmp18737)

tmp18739 := GCons(__e, symread_1from_1string, tmp18738)

tmp18740 := GCons(__e, symread_1byte, tmp18739)

tmp18741 := GCons(__e, symread_1file_1as_1string, tmp18740)

tmp18742 := GCons(__e, symread_1file_1as_1bytelist, tmp18741)

tmp18743 := GCons(__e, symread_1file, tmp18742)

tmp18744 := GCons(__e, symreceive, tmp18743)

tmp18745 := GCons(__e, symread, tmp18744)

tmp18746 := GCons(__e, symrelease, tmp18745)

tmp18747 := GCons(__e, symremove, tmp18746)

tmp18748 := GCons(__e, symretract, tmp18747)

tmp18749 := GCons(__e, symreverse, tmp18748)

tmp18750 := GCons(__e, symrun, tmp18749)

tmp18751 := GCons(__e, symstr, tmp18750)

tmp18752 := GCons(__e, symsave, tmp18751)

tmp18753 := GCons(__e, symset, tmp18752)

tmp18754 := GCons(__e, symsimple_1error, tmp18753)

tmp18755 := GCons(__e, symsnd, tmp18754)

tmp18756 := GCons(__e, symspecialise, tmp18755)

tmp18757 := GCons(__e, symspy, tmp18756)

tmp18758 := GCons(__e, symsqts, tmp18757)

tmp18759 := GCons(__e, symstep, tmp18758)

tmp18760 := GCons(__e, symstoutput, tmp18759)

tmp18761 := GCons(__e, symsterror, tmp18760)

tmp18762 := GCons(__e, symstinput, tmp18761)

tmp18763 := GCons(__e, symstring, tmp18762)

tmp18764 := GCons(__e, symstream, tmp18763)

tmp18765 := GCons(__e, symstring_1_6n, tmp18764)

tmp18766 := GCons(__e, symstring_2, tmp18765)

tmp18767 := GCons(__e, symsubst, tmp18766)

tmp18768 := GCons(__e, symsum, tmp18767)

tmp18769 := GCons(__e, symstring_1_6symbol, tmp18768)

tmp18770 := GCons(__e, symsymbol_2, tmp18769)

tmp18771 := GCons(__e, symsymbol, tmp18770)

tmp18772 := GCons(__e, symsystem_1S_2, tmp18771)

tmp18773 := GCons(__e, symsynonyms, tmp18772)

tmp18774 := GCons(__e, symsystemf, tmp18773)

tmp18775 := GCons(__e, symtail, tmp18774)

tmp18776 := GCons(__e, symtlv, tmp18775)

tmp18777 := GCons(__e, symtlstr, tmp18776)

tmp18778 := GCons(__e, symtl, tmp18777)

tmp18779 := GCons(__e, symtc, tmp18778)

tmp18780 := GCons(__e, symtc_2, tmp18779)

tmp18781 := GCons(__e, symthaw, tmp18780)

tmp18782 := GCons(__e, symtime, tmp18781)

tmp18783 := GCons(__e, symtrack, tmp18782)

tmp18784 := GCons(__e, symtracked, tmp18783)

tmp18785 := GCons(__e, symtrap_1error, tmp18784)

tmp18786 := GCons(__e, True, tmp18785)

tmp18787 := GCons(__e, symtuple_2, tmp18786)

tmp18788 := GCons(__e, symtype, tmp18787)

tmp18789 := GCons(__e, symreturn, tmp18788)

tmp18790 := GCons(__e, symunabsolute, tmp18789)

tmp18791 := GCons(__e, symundefmacro, tmp18790)

tmp18792 := GCons(__e, symunprofile, tmp18791)

tmp18793 := GCons(__e, symunput, tmp18792)

tmp18794 := GCons(__e, symunion, tmp18793)

tmp18795 := GCons(__e, symunix, tmp18794)

tmp18796 := GCons(__e, symunit, tmp18795)

tmp18797 := GCons(__e, symuntrack, tmp18796)

tmp18798 := GCons(__e, symunspecialise, tmp18797)

tmp18799 := GCons(__e, symupdate_1lambda_1table, tmp18798)

tmp18800 := GCons(__e, symu_b, tmp18799)

tmp18801 := GCons(__e, symuserdefs, tmp18800)

tmp18802 := GCons(__e, symvector_2, tmp18801)

tmp18803 := GCons(__e, symvector, tmp18802)

tmp18804 := GCons(__e, sym_5_1vector, tmp18803)

tmp18805 := GCons(__e, symvector_1_6, tmp18804)

tmp18806 := GCons(__e, symvalue, tmp18805)

tmp18807 := GCons(__e, symvar_2, tmp18806)

tmp18808 := GCons(__e, symvariable_2, tmp18807)

tmp18809 := GCons(__e, symverified, tmp18808)

tmp18810 := GCons(__e, symversion, tmp18809)

tmp18811 := GCons(__e, symwarn, tmp18810)

tmp18812 := GCons(__e, symwhen, tmp18811)

tmp18813 := GCons(__e, symwhere, tmp18812)

tmp18814 := GCons(__e, symwrite_1byte, tmp18813)

tmp18815 := GCons(__e, symwrite_1to_1file, tmp18814)

tmp18816 := GCons(__e, symwrite_1string, tmp18815)

tmp18817 := GCons(__e, symy_1or_1n_2, tmp18816)

tmp18818 := GCons(__e, tmp18587, tmp18817)

tmp18819 := GCons(__e, sym_6_6, tmp18818)

tmp18820 := GCons(__e, sym_5, tmp18819)

tmp18821 := GCons(__e, sym_5_a, tmp18820)

tmp18822 := GCons(__e, sym_7, tmp18821)

tmp18823 := GCons(__e, sym_d, tmp18822)

tmp18824 := GCons(__e, sym_c, tmp18823)

tmp18825 := GCons(__e, sym_1, tmp18824)

tmp18826 := GCons(__e, sym_3, tmp18825)

tmp18827 := GCons(__e, sym_5end_6, tmp18826)

tmp18828 := GCons(__e, sym_5_b_6, tmp18827)

tmp18829 := GCons(__e, sym_c_4, tmp18828)

tmp18830 := GCons(__e, sym_a_a_6, tmp18829)

tmp18831 := GCons(__e, sym_6, tmp18830)

tmp18832 := GCons(__e, sym_6_a, tmp18831)

tmp18833 := GCons(__e, sym_a, tmp18832)

tmp18834 := GCons(__e, sym_a_a, tmp18833)

tmp18835 := GCons(__e, sym_5e_6, tmp18834)

tmp18836 := GCons(__e, sym_1_6, tmp18835)

tmp18837 := GCons(__e, sym_5_1, tmp18836)

tmp18838 := GCons(__e, sym_dhush_d, tmp18837)

tmp18839 := GCons(__e, sym_dporters_d, tmp18838)

tmp18840 := GCons(__e, sym_dport_d, tmp18839)

tmp18841 := GCons(__e, sym_8s, tmp18840)

tmp18842 := GCons(__e, sym_8p, tmp18841)

tmp18843 := GCons(__e, sym_8v, tmp18842)

tmp18844 := GCons(__e, sym_dproperty_1vector_d, tmp18843)

tmp18845 := GCons(__e, sym_drelease_d, tmp18844)

tmp18846 := GCons(__e, sym_dos_d, tmp18845)

tmp18847 := GCons(__e, sym_dmacros_d, tmp18846)

tmp18848 := GCons(__e, sym_dmaximum_1print_1sequence_1size_d, tmp18847)

tmp18849 := GCons(__e, sym_dversion_d, tmp18848)

tmp18850 := GCons(__e, sym_dhome_1directory_d, tmp18849)

tmp18851 := GCons(__e, sym_dstoutput_d, tmp18850)

tmp18852 := GCons(__e, sym_dsterror_d, tmp18851)

tmp18853 := GCons(__e, sym_dstinput_d, tmp18852)

tmp18854 := GCons(__e, sym_dimplementation_d, tmp18853)

tmp18855 := GCons(__e, sym_dlanguage_d, tmp18854)

tmp18856 := GCons(__e, sym__, tmp18855)

tmp18857 := GCons(__e, tmp18586, tmp18856)

tmp18858 := GCons(__e, tmp18585, tmp18857)

tmp18859 := GCons(__e, tmp18584, tmp18858)

tmp18860 := GCons(__e, tmp18583, tmp18859)

tmp18861 := GCons(__e, sym_e_e, tmp18860)

tmp18862 := GCons(__e, sym_5_1_1, tmp18861)

tmp18863 := GCons(__e, sym_1_1_6, tmp18862)

tmp18864 := GCons(__e, sym_i, tmp18863)

tmp18865 := GCons(__e, sym_j, tmp18864)

tmp18866 := GCons(__e, sym_b, tmp18865)

tmp18867 := GValue(__e, sym_dproperty_1vector_d)

tmp18868 := Call4(__e, SymFn(symput), symshen, symshen_4external_1symbols, tmp18866, tmp18867)


_ = tmp18868

tmp18869 := PrimGuard1(__e, symabsvector, PrimAbsvector, MakeInteger(0))

return PrimGuard2(__e, symset, PrimSet, symshen_4_dempty_1absvector_d, tmp18869)


panic("unreachable")
})

tmp18870 := Call2(__e, ns2_1set, symshen_4initialise_1environment, tmp18106)


_ = tmp18870

tmp18871 := MakeNative0(func(__e *ControlFlow) Obj {
tmp18872 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, Nil)

_ = tmp18872

tmp18873 := MakeNative1(func(__e *ControlFlow, V6100 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6096 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6097 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6098 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6099 Obj) Obj {
tmp18874 := Call1(__e, SymFn(symshen_4newpv), B6096)


let__18019 := tmp18874
_ = let__18019

tmp18875 := Call1(__e, SymFn(symshen_4newpv), B6096)


let__18020 := tmp18875
_ = let__18020

tmp18876 := GCons(__e, let__18020, Nil)

tmp18877 := GCons(__e, symlist, tmp18876)

tmp18878 := GCons(__e, tmp18877, Nil)

tmp18879 := GCons(__e, sym_1_1_6, tmp18878)

tmp18880 := GCons(__e, let__18019, tmp18879)

tmp18881 := GCons(__e, symsymbol, Nil)

tmp18882 := GCons(__e, sym_1_1_6, tmp18881)

tmp18883 := GCons(__e, tmp18880, tmp18882)

tmp18884 := GCons(__e, tmp18883, Nil)

tmp18885 := GCons(__e, sym_1_1_6, tmp18884)

tmp18886 := GCons(__e, symsymbol, tmp18885)

tmp18887 := Call6(__e, SymFn(symis_b), V6100, tmp18886, B6096, L6097, Key6098, C6099)


tmp18888 := Call2(__e, SymFn(symshen_4gc), B6096, tmp18887)


return TailCall2(__e, SymFn(symshen_4gc), B6096, tmp18888)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18889 := GValue(__e, symshen_4_dsigf_d)

tmp18890 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4register_1source_1form, tmp18873, tmp18889)


tmp18891 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18890)

_ = tmp18891

tmp18892 := MakeNative1(func(__e *ControlFlow, V6105 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6101 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6102 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6103 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6104 Obj) Obj {
tmp18893 := GCons(__e, symsymbol, Nil)

tmp18894 := GCons(__e, sym_1_1_6, tmp18893)

tmp18895 := GCons(__e, symsymbol, tmp18894)

return TailCall6(__e, SymFn(symis_b), V6105, tmp18895, B6101, L6102, Key6103, C6104)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18896 := GValue(__e, symshen_4_dsigf_d)

tmp18897 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4unregister_1source_1form, tmp18892, tmp18896)


tmp18898 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18897)

_ = tmp18898

tmp18899 := MakeNative1(func(__e *ControlFlow, V6110 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6106 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6107 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6108 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6109 Obj) Obj {
tmp18900 := Call1(__e, SymFn(symshen_4newpv), B6106)


let__18021 := tmp18900
_ = let__18021

tmp18901 := GCons(__e, let__18021, Nil)

tmp18902 := GCons(__e, sym_1_1_6, tmp18901)

tmp18903 := Call6(__e, SymFn(symis_b), V6110, tmp18902, B6106, L6107, Key6108, C6109)


return TailCall2(__e, SymFn(symshen_4gc), B6106, tmp18903)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18904 := GValue(__e, symshen_4_dsigf_d)

tmp18905 := Call3(__e, SymFn(symshen_4assoc_1_6), symabort, tmp18899, tmp18904)


tmp18906 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18905)

_ = tmp18906

tmp18907 := MakeNative1(func(__e *ControlFlow, V6115 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6111 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6112 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6113 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6114 Obj) Obj {
tmp18908 := GCons(__e, symstring, Nil)

tmp18909 := GCons(__e, symlist, tmp18908)

tmp18910 := GCons(__e, tmp18909, Nil)

tmp18911 := GCons(__e, sym_1_1_6, tmp18910)

tmp18912 := GCons(__e, symstring, tmp18911)

return TailCall6(__e, SymFn(symis_b), V6115, tmp18912, B6111, L6112, Key6113, C6114)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18913 := GValue(__e, symshen_4_dsigf_d)

tmp18914 := Call3(__e, SymFn(symshen_4assoc_1_6), symabsolute, tmp18907, tmp18913)


tmp18915 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18914)

_ = tmp18915

tmp18916 := MakeNative1(func(__e *ControlFlow, V6120 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6116 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6117 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6118 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6119 Obj) Obj {
tmp18917 := Call1(__e, SymFn(symshen_4newpv), B6116)


let__18022 := tmp18917
_ = let__18022

tmp18918 := GCons(__e, symboolean, Nil)

tmp18919 := GCons(__e, sym_1_1_6, tmp18918)

tmp18920 := GCons(__e, let__18022, tmp18919)

tmp18921 := Call6(__e, SymFn(symis_b), V6120, tmp18920, B6116, L6117, Key6118, C6119)


return TailCall2(__e, SymFn(symshen_4gc), B6116, tmp18921)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18922 := GValue(__e, symshen_4_dsigf_d)

tmp18923 := Call3(__e, SymFn(symshen_4assoc_1_6), symabsvector_2, tmp18916, tmp18922)


tmp18924 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18923)

_ = tmp18924

tmp18925 := MakeNative1(func(__e *ControlFlow, V6126 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6122 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6123 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6124 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6125 Obj) Obj {
tmp18926 := Call1(__e, SymFn(symshen_4newpv), B6122)


let__18023 := tmp18926
_ = let__18023

tmp18927 := GCons(__e, let__18023, Nil)

tmp18928 := GCons(__e, symlist, tmp18927)

tmp18929 := GCons(__e, let__18023, Nil)

tmp18930 := GCons(__e, symlist, tmp18929)

tmp18931 := GCons(__e, tmp18930, Nil)

tmp18932 := GCons(__e, sym_1_1_6, tmp18931)

tmp18933 := GCons(__e, tmp18928, tmp18932)

tmp18934 := GCons(__e, tmp18933, Nil)

tmp18935 := GCons(__e, sym_1_1_6, tmp18934)

tmp18936 := GCons(__e, let__18023, tmp18935)

tmp18937 := Call6(__e, SymFn(symis_b), V6126, tmp18936, B6122, L6123, Key6124, C6125)


return TailCall2(__e, SymFn(symshen_4gc), B6122, tmp18937)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18938 := GValue(__e, symshen_4_dsigf_d)

tmp18939 := Call3(__e, SymFn(symshen_4assoc_1_6), symadjoin, tmp18925, tmp18938)


tmp18940 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18939)

_ = tmp18940

tmp18941 := MakeNative1(func(__e *ControlFlow, V6131 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6127 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6128 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6129 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6130 Obj) Obj {
tmp18942 := GCons(__e, symboolean, Nil)

tmp18943 := GCons(__e, sym_1_1_6, tmp18942)

tmp18944 := GCons(__e, symboolean, tmp18943)

tmp18945 := GCons(__e, tmp18944, Nil)

tmp18946 := GCons(__e, sym_1_1_6, tmp18945)

tmp18947 := GCons(__e, symboolean, tmp18946)

return TailCall6(__e, SymFn(symis_b), V6131, tmp18947, B6127, L6128, Key6129, C6130)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18948 := GValue(__e, symshen_4_dsigf_d)

tmp18949 := Call3(__e, SymFn(symshen_4assoc_1_6), symand, tmp18941, tmp18948)


tmp18950 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18949)

_ = tmp18950

tmp18951 := MakeNative1(func(__e *ControlFlow, V6136 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6132 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6133 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6134 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6135 Obj) Obj {
tmp18952 := Call1(__e, SymFn(symshen_4newpv), B6132)


let__18024 := tmp18952
_ = let__18024

tmp18953 := GCons(__e, symstring, Nil)

tmp18954 := GCons(__e, sym_1_1_6, tmp18953)

tmp18955 := GCons(__e, symsymbol, tmp18954)

tmp18956 := GCons(__e, tmp18955, Nil)

tmp18957 := GCons(__e, sym_1_1_6, tmp18956)

tmp18958 := GCons(__e, symstring, tmp18957)

tmp18959 := GCons(__e, tmp18958, Nil)

tmp18960 := GCons(__e, sym_1_1_6, tmp18959)

tmp18961 := GCons(__e, let__18024, tmp18960)

tmp18962 := Call6(__e, SymFn(symis_b), V6136, tmp18961, B6132, L6133, Key6134, C6135)


return TailCall2(__e, SymFn(symshen_4gc), B6132, tmp18962)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18963 := GValue(__e, symshen_4_dsigf_d)

tmp18964 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4app, tmp18951, tmp18963)


tmp18965 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18964)

_ = tmp18965

tmp18966 := MakeNative1(func(__e *ControlFlow, V6143 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6139 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6140 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6141 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6142 Obj) Obj {
tmp18967 := Call1(__e, SymFn(symshen_4newpv), B6139)


let__18025 := tmp18967
_ = let__18025

tmp18968 := GCons(__e, let__18025, Nil)

tmp18969 := GCons(__e, symlist, tmp18968)

tmp18970 := GCons(__e, let__18025, Nil)

tmp18971 := GCons(__e, symlist, tmp18970)

tmp18972 := GCons(__e, let__18025, Nil)

tmp18973 := GCons(__e, symlist, tmp18972)

tmp18974 := GCons(__e, tmp18973, Nil)

tmp18975 := GCons(__e, sym_1_1_6, tmp18974)

tmp18976 := GCons(__e, tmp18971, tmp18975)

tmp18977 := GCons(__e, tmp18976, Nil)

tmp18978 := GCons(__e, sym_1_1_6, tmp18977)

tmp18979 := GCons(__e, tmp18969, tmp18978)

tmp18980 := Call6(__e, SymFn(symis_b), V6143, tmp18979, B6139, L6140, Key6141, C6142)


return TailCall2(__e, SymFn(symshen_4gc), B6139, tmp18980)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18981 := GValue(__e, symshen_4_dsigf_d)

tmp18982 := Call3(__e, SymFn(symshen_4assoc_1_6), symappend, tmp18966, tmp18981)


tmp18983 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18982)

_ = tmp18983

tmp18984 := MakeNative1(func(__e *ControlFlow, V6148 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6144 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6145 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6146 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6147 Obj) Obj {
tmp18985 := Call1(__e, SymFn(symshen_4newpv), B6144)


let__18026 := tmp18985
_ = let__18026

tmp18986 := GCons(__e, symnumber, Nil)

tmp18987 := GCons(__e, sym_1_1_6, tmp18986)

tmp18988 := GCons(__e, let__18026, tmp18987)

tmp18989 := Call6(__e, SymFn(symis_b), V6148, tmp18988, B6144, L6145, Key6146, C6147)


return TailCall2(__e, SymFn(symshen_4gc), B6144, tmp18989)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp18990 := GValue(__e, symshen_4_dsigf_d)

tmp18991 := Call3(__e, SymFn(symshen_4assoc_1_6), symarity, tmp18984, tmp18990)


tmp18992 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp18991)

_ = tmp18992

tmp18993 := MakeNative1(func(__e *ControlFlow, V6154 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6150 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6151 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6152 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6153 Obj) Obj {
tmp18994 := Call1(__e, SymFn(symshen_4newpv), B6150)


let__18027 := tmp18994
_ = let__18027

tmp18995 := GCons(__e, let__18027, Nil)

tmp18996 := GCons(__e, symlist, tmp18995)

tmp18997 := GCons(__e, tmp18996, Nil)

tmp18998 := GCons(__e, symlist, tmp18997)

tmp18999 := GCons(__e, let__18027, Nil)

tmp19000 := GCons(__e, symlist, tmp18999)

tmp19001 := GCons(__e, tmp19000, Nil)

tmp19002 := GCons(__e, sym_1_1_6, tmp19001)

tmp19003 := GCons(__e, tmp18998, tmp19002)

tmp19004 := GCons(__e, tmp19003, Nil)

tmp19005 := GCons(__e, sym_1_1_6, tmp19004)

tmp19006 := GCons(__e, let__18027, tmp19005)

tmp19007 := Call6(__e, SymFn(symis_b), V6154, tmp19006, B6150, L6151, Key6152, C6153)


return TailCall2(__e, SymFn(symshen_4gc), B6150, tmp19007)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19008 := GValue(__e, symshen_4_dsigf_d)

tmp19009 := Call3(__e, SymFn(symshen_4assoc_1_6), symassoc, tmp18993, tmp19008)


tmp19010 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19009)

_ = tmp19010

tmp19011 := MakeNative1(func(__e *ControlFlow, V6159 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6155 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6156 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6157 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6158 Obj) Obj {
tmp19012 := Call1(__e, SymFn(symshen_4newpv), B6155)


let__18028 := tmp19012
_ = let__18028

tmp19013 := GCons(__e, symboolean, Nil)

tmp19014 := GCons(__e, sym_1_1_6, tmp19013)

tmp19015 := GCons(__e, let__18028, tmp19014)

tmp19016 := Call6(__e, SymFn(symis_b), V6159, tmp19015, B6155, L6156, Key6157, C6158)


return TailCall2(__e, SymFn(symshen_4gc), B6155, tmp19016)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19017 := GValue(__e, symshen_4_dsigf_d)

tmp19018 := Call3(__e, SymFn(symshen_4assoc_1_6), symatom_2, tmp19011, tmp19017)


tmp19019 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19018)

_ = tmp19019

tmp19020 := MakeNative1(func(__e *ControlFlow, V6164 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6160 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6161 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6162 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6163 Obj) Obj {
tmp19021 := Call1(__e, SymFn(symshen_4newpv), B6160)


let__18029 := tmp19021
_ = let__18029

tmp19022 := GCons(__e, symboolean, Nil)

tmp19023 := GCons(__e, sym_1_1_6, tmp19022)

tmp19024 := GCons(__e, let__18029, tmp19023)

tmp19025 := Call6(__e, SymFn(symis_b), V6164, tmp19024, B6160, L6161, Key6162, C6163)


return TailCall2(__e, SymFn(symshen_4gc), B6160, tmp19025)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19026 := GValue(__e, symshen_4_dsigf_d)

tmp19027 := Call3(__e, SymFn(symshen_4assoc_1_6), symboolean_2, tmp19020, tmp19026)


tmp19028 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19027)

_ = tmp19028

tmp19029 := MakeNative1(func(__e *ControlFlow, V6169 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6165 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6166 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6167 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6168 Obj) Obj {
tmp19030 := GCons(__e, symstring, Nil)

tmp19031 := GCons(__e, sym_1_1_6, tmp19030)

tmp19032 := GCons(__e, symstring, tmp19031)

return TailCall6(__e, SymFn(symis_b), V6169, tmp19032, B6165, L6166, Key6167, C6168)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19033 := GValue(__e, symshen_4_dsigf_d)

tmp19034 := Call3(__e, SymFn(symshen_4assoc_1_6), symbootstrap, tmp19029, tmp19033)


tmp19035 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19034)

_ = tmp19035

tmp19036 := MakeNative1(func(__e *ControlFlow, V6174 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6170 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6171 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6172 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6173 Obj) Obj {
tmp19037 := GCons(__e, symboolean, Nil)

tmp19038 := GCons(__e, sym_1_1_6, tmp19037)

tmp19039 := GCons(__e, symsymbol, tmp19038)

return TailCall6(__e, SymFn(symis_b), V6174, tmp19039, B6170, L6171, Key6172, C6173)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19040 := GValue(__e, symshen_4_dsigf_d)

tmp19041 := Call3(__e, SymFn(symshen_4assoc_1_6), symbound_2, tmp19036, tmp19040)


tmp19042 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19041)

_ = tmp19042

tmp19043 := MakeNative1(func(__e *ControlFlow, V6179 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6175 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6176 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6177 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6178 Obj) Obj {
tmp19044 := Call1(__e, SymFn(symshen_4newpv), B6175)


let__18030 := tmp19044
_ = let__18030

tmp19045 := GCons(__e, let__18030, Nil)

tmp19046 := GCons(__e, symlist, tmp19045)

tmp19047 := GCons(__e, symboolean, Nil)

tmp19048 := GCons(__e, sym_1_1_6, tmp19047)

tmp19049 := GCons(__e, tmp19046, tmp19048)

tmp19050 := Call6(__e, SymFn(symis_b), V6179, tmp19049, B6175, L6176, Key6177, C6178)


return TailCall2(__e, SymFn(symshen_4gc), B6175, tmp19050)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19051 := GValue(__e, symshen_4_dsigf_d)

tmp19052 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4ccons_2, tmp19043, tmp19051)


tmp19053 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19052)

_ = tmp19053

tmp19054 := MakeNative1(func(__e *ControlFlow, V6184 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6180 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6181 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6182 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6183 Obj) Obj {
tmp19055 := GCons(__e, symstring, Nil)

tmp19056 := GCons(__e, sym_1_1_6, tmp19055)

tmp19057 := GCons(__e, symstring, tmp19056)

return TailCall6(__e, SymFn(symis_b), V6184, tmp19057, B6180, L6181, Key6182, C6183)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19058 := GValue(__e, symshen_4_dsigf_d)

tmp19059 := Call3(__e, SymFn(symshen_4assoc_1_6), symcd, tmp19054, tmp19058)


tmp19060 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19059)

_ = tmp19060

tmp19061 := MakeNative1(func(__e *ControlFlow, V6190 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6186 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6187 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6188 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6189 Obj) Obj {
tmp19062 := Call1(__e, SymFn(symshen_4newpv), B6186)


let__18031 := tmp19062
_ = let__18031

tmp19063 := Call1(__e, SymFn(symshen_4newpv), B6186)


let__18032 := tmp19063
_ = let__18032

tmp19064 := GCons(__e, let__18031, Nil)

tmp19065 := GCons(__e, symstream, tmp19064)

tmp19066 := GCons(__e, let__18032, Nil)

tmp19067 := GCons(__e, symlist, tmp19066)

tmp19068 := GCons(__e, tmp19067, Nil)

tmp19069 := GCons(__e, sym_1_1_6, tmp19068)

tmp19070 := GCons(__e, tmp19065, tmp19069)

tmp19071 := Call6(__e, SymFn(symis_b), V6190, tmp19070, B6186, L6187, Key6188, C6189)


tmp19072 := Call2(__e, SymFn(symshen_4gc), B6186, tmp19071)


return TailCall2(__e, SymFn(symshen_4gc), B6186, tmp19072)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19073 := GValue(__e, symshen_4_dsigf_d)

tmp19074 := Call3(__e, SymFn(symshen_4assoc_1_6), symclose, tmp19061, tmp19073)


tmp19075 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19074)

_ = tmp19075

tmp19076 := MakeNative1(func(__e *ControlFlow, V6195 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6191 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6192 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6193 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6194 Obj) Obj {
tmp19077 := GCons(__e, symstring, Nil)

tmp19078 := GCons(__e, sym_1_1_6, tmp19077)

tmp19079 := GCons(__e, symstring, tmp19078)

tmp19080 := GCons(__e, tmp19079, Nil)

tmp19081 := GCons(__e, sym_1_1_6, tmp19080)

tmp19082 := GCons(__e, symstring, tmp19081)

return TailCall6(__e, SymFn(symis_b), V6195, tmp19082, B6191, L6192, Key6193, C6194)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19083 := GValue(__e, symshen_4_dsigf_d)

tmp19084 := Call3(__e, SymFn(symshen_4assoc_1_6), symcn, tmp19076, tmp19083)


tmp19085 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19084)

_ = tmp19085

tmp19086 := MakeNative1(func(__e *ControlFlow, V6200 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6196 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6197 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6198 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6199 Obj) Obj {
tmp19087 := Call1(__e, SymFn(symshen_4newpv), B6196)


let__18033 := tmp19087
_ = let__18033

tmp19088 := GCons(__e, let__18033, Nil)

tmp19089 := GCons(__e, symstream, tmp19088)

tmp19090 := GCons(__e, symboolean, Nil)

tmp19091 := GCons(__e, sym_1_1_6, tmp19090)

tmp19092 := GCons(__e, tmp19089, tmp19091)

tmp19093 := Call6(__e, SymFn(symis_b), V6200, tmp19092, B6196, L6197, Key6198, C6199)


return TailCall2(__e, SymFn(symshen_4gc), B6196, tmp19093)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19094 := GValue(__e, symshen_4_dsigf_d)

tmp19095 := Call3(__e, SymFn(symshen_4assoc_1_6), symchar_1stream_2, tmp19086, tmp19094)


tmp19096 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19095)

_ = tmp19096

tmp19097 := MakeNative1(func(__e *ControlFlow, V6207 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6203 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6204 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6205 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6206 Obj) Obj {
tmp19098 := Call1(__e, SymFn(symshen_4newpv), B6203)


let__18034 := tmp19098
_ = let__18034

tmp19099 := Call1(__e, SymFn(symshen_4newpv), B6203)


let__18035 := tmp19099
_ = let__18035

tmp19100 := GCons(__e, let__18034, Nil)

tmp19101 := GCons(__e, symlist, tmp19100)

tmp19102 := GCons(__e, let__18034, Nil)

tmp19103 := GCons(__e, symlist, tmp19102)

tmp19104 := GCons(__e, let__18035, Nil)

tmp19105 := GCons(__e, tmp19103, tmp19104)

tmp19106 := GCons(__e, symstr, tmp19105)

tmp19107 := GCons(__e, tmp19106, Nil)

tmp19108 := GCons(__e, sym_1_1_6, tmp19107)

tmp19109 := GCons(__e, tmp19101, tmp19108)

tmp19110 := GCons(__e, let__18034, Nil)

tmp19111 := GCons(__e, symlist, tmp19110)

tmp19112 := GCons(__e, let__18035, Nil)

tmp19113 := GCons(__e, sym_1_1_6, tmp19112)

tmp19114 := GCons(__e, tmp19111, tmp19113)

tmp19115 := GCons(__e, tmp19114, Nil)

tmp19116 := GCons(__e, sym_1_1_6, tmp19115)

tmp19117 := GCons(__e, tmp19109, tmp19116)

tmp19118 := Call6(__e, SymFn(symis_b), V6207, tmp19117, B6203, L6204, Key6205, C6206)


tmp19119 := Call2(__e, SymFn(symshen_4gc), B6203, tmp19118)


return TailCall2(__e, SymFn(symshen_4gc), B6203, tmp19119)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19120 := GValue(__e, symshen_4_dsigf_d)

tmp19121 := Call3(__e, SymFn(symshen_4assoc_1_6), symcompile, tmp19097, tmp19120)


tmp19122 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19121)

_ = tmp19122

tmp19123 := MakeNative1(func(__e *ControlFlow, V6212 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6208 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6209 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6210 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6211 Obj) Obj {
tmp19124 := Call1(__e, SymFn(symshen_4newpv), B6208)


let__18036 := tmp19124
_ = let__18036

tmp19125 := GCons(__e, symboolean, Nil)

tmp19126 := GCons(__e, sym_1_1_6, tmp19125)

tmp19127 := GCons(__e, let__18036, tmp19126)

tmp19128 := Call6(__e, SymFn(symis_b), V6212, tmp19127, B6208, L6209, Key6210, C6211)


return TailCall2(__e, SymFn(symshen_4gc), B6208, tmp19128)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19129 := GValue(__e, symshen_4_dsigf_d)

tmp19130 := Call3(__e, SymFn(symshen_4assoc_1_6), symcons_2, tmp19123, tmp19129)


tmp19131 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19130)

_ = tmp19131

tmp19132 := MakeNative1(func(__e *ControlFlow, V6217 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6213 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6214 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6215 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6216 Obj) Obj {
tmp19133 := GCons(__e, symsymbol, Nil)

tmp19134 := GCons(__e, symlist, tmp19133)

tmp19135 := GCons(__e, tmp19134, Nil)

tmp19136 := GCons(__e, sym_1_1_6, tmp19135)

return TailCall6(__e, SymFn(symis_b), V6217, tmp19136, B6213, L6214, Key6215, C6216)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19137 := GValue(__e, symshen_4_dsigf_d)

tmp19138 := Call3(__e, SymFn(symshen_4assoc_1_6), symdatatypes, tmp19132, tmp19137)


tmp19139 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19138)

_ = tmp19139

tmp19140 := MakeNative1(func(__e *ControlFlow, V6222 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6218 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6219 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6220 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6221 Obj) Obj {
tmp19141 := GCons(__e, symsymbol, Nil)

tmp19142 := GCons(__e, sym_1_1_6, tmp19141)

tmp19143 := GCons(__e, symsymbol, tmp19142)

return TailCall6(__e, SymFn(symis_b), V6222, tmp19143, B6218, L6219, Key6220, C6221)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19144 := GValue(__e, symshen_4_dsigf_d)

tmp19145 := Call3(__e, SymFn(symshen_4assoc_1_6), symdestroy, tmp19140, tmp19144)


tmp19146 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19145)

_ = tmp19146

tmp19147 := MakeNative1(func(__e *ControlFlow, V6229 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6225 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6226 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6227 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6228 Obj) Obj {
tmp19148 := Call1(__e, SymFn(symshen_4newpv), B6225)


let__18037 := tmp19148
_ = let__18037

tmp19149 := GCons(__e, let__18037, Nil)

tmp19150 := GCons(__e, symlist, tmp19149)

tmp19151 := GCons(__e, let__18037, Nil)

tmp19152 := GCons(__e, symlist, tmp19151)

tmp19153 := GCons(__e, let__18037, Nil)

tmp19154 := GCons(__e, symlist, tmp19153)

tmp19155 := GCons(__e, tmp19154, Nil)

tmp19156 := GCons(__e, sym_1_1_6, tmp19155)

tmp19157 := GCons(__e, tmp19152, tmp19156)

tmp19158 := GCons(__e, tmp19157, Nil)

tmp19159 := GCons(__e, sym_1_1_6, tmp19158)

tmp19160 := GCons(__e, tmp19150, tmp19159)

tmp19161 := Call6(__e, SymFn(symis_b), V6229, tmp19160, B6225, L6226, Key6227, C6228)


return TailCall2(__e, SymFn(symshen_4gc), B6225, tmp19161)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19162 := GValue(__e, symshen_4_dsigf_d)

tmp19163 := Call3(__e, SymFn(symshen_4assoc_1_6), symdifference, tmp19147, tmp19162)


tmp19164 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19163)

_ = tmp19164

tmp19165 := MakeNative1(func(__e *ControlFlow, V6234 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6230 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6231 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6232 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6233 Obj) Obj {
tmp19166 := Call1(__e, SymFn(symshen_4newpv), B6230)


let__18038 := tmp19166
_ = let__18038

tmp19167 := Call1(__e, SymFn(symshen_4newpv), B6230)


let__18039 := tmp19167
_ = let__18039

tmp19168 := GCons(__e, let__18039, Nil)

tmp19169 := GCons(__e, sym_1_1_6, tmp19168)

tmp19170 := GCons(__e, let__18039, tmp19169)

tmp19171 := GCons(__e, tmp19170, Nil)

tmp19172 := GCons(__e, sym_1_1_6, tmp19171)

tmp19173 := GCons(__e, let__18038, tmp19172)

tmp19174 := Call6(__e, SymFn(symis_b), V6234, tmp19173, B6230, L6231, Key6232, C6233)


tmp19175 := Call2(__e, SymFn(symshen_4gc), B6230, tmp19174)


return TailCall2(__e, SymFn(symshen_4gc), B6230, tmp19175)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19176 := GValue(__e, symshen_4_dsigf_d)

tmp19177 := Call3(__e, SymFn(symshen_4assoc_1_6), symdo, tmp19165, tmp19176)


tmp19178 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19177)

_ = tmp19178

tmp19179 := MakeNative1(func(__e *ControlFlow, V6241 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6237 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6238 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6239 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6240 Obj) Obj {
tmp19180 := Call1(__e, SymFn(symshen_4newpv), B6237)


let__18040 := tmp19180
_ = let__18040

tmp19181 := Call1(__e, SymFn(symshen_4newpv), B6237)


let__18041 := tmp19181
_ = let__18041

tmp19182 := GCons(__e, let__18040, Nil)

tmp19183 := GCons(__e, symlist, tmp19182)

tmp19184 := GCons(__e, let__18040, Nil)

tmp19185 := GCons(__e, symlist, tmp19184)

tmp19186 := GCons(__e, let__18041, Nil)

tmp19187 := GCons(__e, symlist, tmp19186)

tmp19188 := GCons(__e, tmp19187, Nil)

tmp19189 := GCons(__e, tmp19185, tmp19188)

tmp19190 := GCons(__e, symstr, tmp19189)

tmp19191 := GCons(__e, tmp19190, Nil)

tmp19192 := GCons(__e, sym_1_1_6, tmp19191)

tmp19193 := GCons(__e, tmp19183, tmp19192)

tmp19194 := Call6(__e, SymFn(symis_b), V6241, tmp19193, B6237, L6238, Key6239, C6240)


tmp19195 := Call2(__e, SymFn(symshen_4gc), B6237, tmp19194)


return TailCall2(__e, SymFn(symshen_4gc), B6237, tmp19195)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19196 := GValue(__e, symshen_4_dsigf_d)

tmp19197 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_5e_6, tmp19179, tmp19196)


tmp19198 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19197)

_ = tmp19198

tmp19199 := MakeNative1(func(__e *ControlFlow, V6248 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6244 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6245 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6246 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6247 Obj) Obj {
tmp19200 := Call1(__e, SymFn(symshen_4newpv), B6244)


let__18042 := tmp19200
_ = let__18042

tmp19201 := Call1(__e, SymFn(symshen_4newpv), B6244)


let__18043 := tmp19201
_ = let__18043

tmp19202 := GCons(__e, let__18043, Nil)

tmp19203 := GCons(__e, symlist, tmp19202)

tmp19204 := GCons(__e, let__18042, Nil)

tmp19205 := GCons(__e, symlist, tmp19204)

tmp19206 := GCons(__e, let__18043, Nil)

tmp19207 := GCons(__e, symlist, tmp19206)

tmp19208 := GCons(__e, tmp19207, Nil)

tmp19209 := GCons(__e, tmp19205, tmp19208)

tmp19210 := GCons(__e, symstr, tmp19209)

tmp19211 := GCons(__e, tmp19210, Nil)

tmp19212 := GCons(__e, sym_1_1_6, tmp19211)

tmp19213 := GCons(__e, tmp19203, tmp19212)

tmp19214 := Call6(__e, SymFn(symis_b), V6248, tmp19213, B6244, L6245, Key6246, C6247)


tmp19215 := Call2(__e, SymFn(symshen_4gc), B6244, tmp19214)


return TailCall2(__e, SymFn(symshen_4gc), B6244, tmp19215)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19216 := GValue(__e, symshen_4_dsigf_d)

tmp19217 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_5_b_6, tmp19199, tmp19216)


tmp19218 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19217)

_ = tmp19218

tmp19219 := MakeNative1(func(__e *ControlFlow, V6255 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6251 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6252 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6253 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6254 Obj) Obj {
tmp19220 := Call1(__e, SymFn(symshen_4newpv), B6251)


let__18044 := tmp19220
_ = let__18044

tmp19221 := Call1(__e, SymFn(symshen_4newpv), B6251)


let__18045 := tmp19221
_ = let__18045

tmp19222 := GCons(__e, let__18044, Nil)

tmp19223 := GCons(__e, symlist, tmp19222)

tmp19224 := GCons(__e, let__18044, Nil)

tmp19225 := GCons(__e, symlist, tmp19224)

tmp19226 := GCons(__e, let__18045, Nil)

tmp19227 := GCons(__e, symlist, tmp19226)

tmp19228 := GCons(__e, tmp19227, Nil)

tmp19229 := GCons(__e, tmp19225, tmp19228)

tmp19230 := GCons(__e, symstr, tmp19229)

tmp19231 := GCons(__e, tmp19230, Nil)

tmp19232 := GCons(__e, sym_1_1_6, tmp19231)

tmp19233 := GCons(__e, tmp19223, tmp19232)

tmp19234 := Call6(__e, SymFn(symis_b), V6255, tmp19233, B6251, L6252, Key6253, C6254)


tmp19235 := Call2(__e, SymFn(symshen_4gc), B6251, tmp19234)


return TailCall2(__e, SymFn(symshen_4gc), B6251, tmp19235)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19236 := GValue(__e, symshen_4_dsigf_d)

tmp19237 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_5end_6, tmp19219, tmp19236)


tmp19238 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19237)

_ = tmp19238

tmp19239 := MakeNative1(func(__e *ControlFlow, V6260 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6256 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6257 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6258 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6259 Obj) Obj {
tmp19240 := Call1(__e, SymFn(symshen_4newpv), B6256)


let__18046 := tmp19240
_ = let__18046

tmp19241 := Call1(__e, SymFn(symshen_4newpv), B6256)


let__18047 := tmp19241
_ = let__18047

tmp19242 := GCons(__e, let__18046, Nil)

tmp19243 := GCons(__e, symlist, tmp19242)

tmp19244 := GCons(__e, let__18047, Nil)

tmp19245 := GCons(__e, tmp19243, tmp19244)

tmp19246 := GCons(__e, symstr, tmp19245)

tmp19247 := GCons(__e, symboolean, Nil)

tmp19248 := GCons(__e, sym_1_1_6, tmp19247)

tmp19249 := GCons(__e, tmp19246, tmp19248)

tmp19250 := Call6(__e, SymFn(symis_b), V6260, tmp19249, B6256, L6257, Key6258, C6259)


tmp19251 := Call2(__e, SymFn(symshen_4gc), B6256, tmp19250)


return TailCall2(__e, SymFn(symshen_4gc), B6256, tmp19251)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19252 := GValue(__e, symshen_4_dsigf_d)

tmp19253 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4parse_1failure_2, tmp19239, tmp19252)


tmp19254 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19253)

_ = tmp19254

tmp19255 := MakeNative1(func(__e *ControlFlow, V6265 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6261 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6262 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6263 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6264 Obj) Obj {
tmp19256 := Call1(__e, SymFn(symshen_4newpv), B6261)


let__18048 := tmp19256
_ = let__18048

tmp19257 := Call1(__e, SymFn(symshen_4newpv), B6261)


let__18049 := tmp19257
_ = let__18049

tmp19258 := GCons(__e, let__18048, Nil)

tmp19259 := GCons(__e, symlist, tmp19258)

tmp19260 := GCons(__e, let__18049, Nil)

tmp19261 := GCons(__e, tmp19259, tmp19260)

tmp19262 := GCons(__e, symstr, tmp19261)

tmp19263 := GCons(__e, tmp19262, Nil)

tmp19264 := GCons(__e, sym_1_1_6, tmp19263)

tmp19265 := Call6(__e, SymFn(symis_b), V6265, tmp19264, B6261, L6262, Key6263, C6264)


tmp19266 := Call2(__e, SymFn(symshen_4gc), B6261, tmp19265)


return TailCall2(__e, SymFn(symshen_4gc), B6261, tmp19266)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19267 := GValue(__e, symshen_4_dsigf_d)

tmp19268 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4parse_1failure, tmp19255, tmp19267)


tmp19269 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19268)

_ = tmp19269

tmp19270 := MakeNative1(func(__e *ControlFlow, V6270 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6266 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6267 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6268 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6269 Obj) Obj {
tmp19271 := Call1(__e, SymFn(symshen_4newpv), B6266)


let__18050 := tmp19271
_ = let__18050

tmp19272 := Call1(__e, SymFn(symshen_4newpv), B6266)


let__18051 := tmp19272
_ = let__18051

tmp19273 := GCons(__e, let__18050, Nil)

tmp19274 := GCons(__e, symlist, tmp19273)

tmp19275 := GCons(__e, let__18051, Nil)

tmp19276 := GCons(__e, tmp19274, tmp19275)

tmp19277 := GCons(__e, symstr, tmp19276)

tmp19278 := GCons(__e, let__18051, Nil)

tmp19279 := GCons(__e, sym_1_1_6, tmp19278)

tmp19280 := GCons(__e, tmp19277, tmp19279)

tmp19281 := Call6(__e, SymFn(symis_b), V6270, tmp19280, B6266, L6267, Key6268, C6269)


tmp19282 := Call2(__e, SymFn(symshen_4gc), B6266, tmp19281)


return TailCall2(__e, SymFn(symshen_4gc), B6266, tmp19282)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19283 := GValue(__e, symshen_4_dsigf_d)

tmp19284 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4_5_1out, tmp19270, tmp19283)


tmp19285 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19284)

_ = tmp19285

tmp19286 := MakeNative1(func(__e *ControlFlow, V6276 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6272 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6273 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6274 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6275 Obj) Obj {
tmp19287 := Call1(__e, SymFn(symshen_4newpv), B6272)


let__18052 := tmp19287
_ = let__18052

tmp19288 := Call1(__e, SymFn(symshen_4newpv), B6272)


let__18053 := tmp19288
_ = let__18053

tmp19289 := GCons(__e, let__18053, Nil)

tmp19290 := GCons(__e, symlist, tmp19289)

tmp19291 := GCons(__e, let__18052, Nil)

tmp19292 := GCons(__e, tmp19290, tmp19291)

tmp19293 := GCons(__e, symstr, tmp19292)

tmp19294 := GCons(__e, let__18053, Nil)

tmp19295 := GCons(__e, symlist, tmp19294)

tmp19296 := GCons(__e, tmp19295, Nil)

tmp19297 := GCons(__e, sym_1_1_6, tmp19296)

tmp19298 := GCons(__e, tmp19293, tmp19297)

tmp19299 := Call6(__e, SymFn(symis_b), V6276, tmp19298, B6272, L6273, Key6274, C6275)


tmp19300 := Call2(__e, SymFn(symshen_4gc), B6272, tmp19299)


return TailCall2(__e, SymFn(symshen_4gc), B6272, tmp19300)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19301 := GValue(__e, symshen_4_dsigf_d)

tmp19302 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4in_1_6, tmp19286, tmp19301)


tmp19303 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19302)

_ = tmp19303

tmp19304 := MakeNative1(func(__e *ControlFlow, V6282 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6278 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6279 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6280 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6281 Obj) Obj {
tmp19305 := Call1(__e, SymFn(symshen_4newpv), B6278)


let__18054 := tmp19305
_ = let__18054

tmp19306 := Call1(__e, SymFn(symshen_4newpv), B6278)


let__18055 := tmp19306
_ = let__18055

tmp19307 := GCons(__e, let__18054, Nil)

tmp19308 := GCons(__e, symlist, tmp19307)

tmp19309 := GCons(__e, let__18054, Nil)

tmp19310 := GCons(__e, symlist, tmp19309)

tmp19311 := GCons(__e, let__18055, Nil)

tmp19312 := GCons(__e, tmp19310, tmp19311)

tmp19313 := GCons(__e, symstr, tmp19312)

tmp19314 := GCons(__e, tmp19313, Nil)

tmp19315 := GCons(__e, sym_1_1_6, tmp19314)

tmp19316 := GCons(__e, let__18055, tmp19315)

tmp19317 := GCons(__e, tmp19316, Nil)

tmp19318 := GCons(__e, sym_1_1_6, tmp19317)

tmp19319 := GCons(__e, tmp19308, tmp19318)

tmp19320 := Call6(__e, SymFn(symis_b), V6282, tmp19319, B6278, L6279, Key6280, C6281)


tmp19321 := Call2(__e, SymFn(symshen_4gc), B6278, tmp19320)


return TailCall2(__e, SymFn(symshen_4gc), B6278, tmp19321)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19322 := GValue(__e, symshen_4_dsigf_d)

tmp19323 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4comb, tmp19304, tmp19322)


tmp19324 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19323)

_ = tmp19324

tmp19325 := MakeNative1(func(__e *ControlFlow, V6287 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6283 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6284 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6285 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6286 Obj) Obj {
tmp19326 := Call1(__e, SymFn(symshen_4newpv), B6283)


let__18056 := tmp19326
_ = let__18056

tmp19327 := GCons(__e, let__18056, Nil)

tmp19328 := GCons(__e, symlist, tmp19327)

tmp19329 := GCons(__e, symboolean, Nil)

tmp19330 := GCons(__e, sym_1_1_6, tmp19329)

tmp19331 := GCons(__e, tmp19328, tmp19330)

tmp19332 := GCons(__e, tmp19331, Nil)

tmp19333 := GCons(__e, sym_1_1_6, tmp19332)

tmp19334 := GCons(__e, let__18056, tmp19333)

tmp19335 := Call6(__e, SymFn(symis_b), V6287, tmp19334, B6283, L6284, Key6285, C6286)


return TailCall2(__e, SymFn(symshen_4gc), B6283, tmp19335)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19336 := GValue(__e, symshen_4_dsigf_d)

tmp19337 := Call3(__e, SymFn(symshen_4assoc_1_6), symelement_2, tmp19325, tmp19336)


tmp19338 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19337)

_ = tmp19338

tmp19339 := MakeNative1(func(__e *ControlFlow, V6292 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6288 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6289 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6290 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6291 Obj) Obj {
tmp19340 := Call1(__e, SymFn(symshen_4newpv), B6288)


let__18057 := tmp19340
_ = let__18057

tmp19341 := GCons(__e, symboolean, Nil)

tmp19342 := GCons(__e, sym_1_1_6, tmp19341)

tmp19343 := GCons(__e, let__18057, tmp19342)

tmp19344 := Call6(__e, SymFn(symis_b), V6292, tmp19343, B6288, L6289, Key6290, C6291)


return TailCall2(__e, SymFn(symshen_4gc), B6288, tmp19344)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19345 := GValue(__e, symshen_4_dsigf_d)

tmp19346 := Call3(__e, SymFn(symshen_4assoc_1_6), symempty_2, tmp19339, tmp19345)


tmp19347 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19346)

_ = tmp19347

tmp19348 := MakeNative1(func(__e *ControlFlow, V6297 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6293 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6294 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6295 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6296 Obj) Obj {
tmp19349 := GCons(__e, symboolean, Nil)

tmp19350 := GCons(__e, sym_1_1_6, tmp19349)

tmp19351 := GCons(__e, symsymbol, tmp19350)

return TailCall6(__e, SymFn(symis_b), V6297, tmp19351, B6293, L6294, Key6295, C6296)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19352 := GValue(__e, symshen_4_dsigf_d)

tmp19353 := Call3(__e, SymFn(symshen_4assoc_1_6), symenable_1type_1theory, tmp19348, tmp19352)


tmp19354 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19353)

_ = tmp19354

tmp19355 := MakeNative1(func(__e *ControlFlow, V6302 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6298 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6299 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6300 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6301 Obj) Obj {
tmp19356 := GCons(__e, symsymbol, Nil)

tmp19357 := GCons(__e, symlist, tmp19356)

tmp19358 := GCons(__e, tmp19357, Nil)

tmp19359 := GCons(__e, sym_1_1_6, tmp19358)

tmp19360 := GCons(__e, symsymbol, tmp19359)

return TailCall6(__e, SymFn(symis_b), V6302, tmp19360, B6298, L6299, Key6300, C6301)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19361 := GValue(__e, symshen_4_dsigf_d)

tmp19362 := Call3(__e, SymFn(symshen_4assoc_1_6), symexternal, tmp19355, tmp19361)


tmp19363 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19362)

_ = tmp19363

tmp19364 := MakeNative1(func(__e *ControlFlow, V6307 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6303 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6304 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6305 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6306 Obj) Obj {
tmp19365 := GCons(__e, symstring, Nil)

tmp19366 := GCons(__e, sym_1_1_6, tmp19365)

tmp19367 := GCons(__e, symexception, tmp19366)

return TailCall6(__e, SymFn(symis_b), V6307, tmp19367, B6303, L6304, Key6305, C6306)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19368 := GValue(__e, symshen_4_dsigf_d)

tmp19369 := Call3(__e, SymFn(symshen_4assoc_1_6), symerror_1to_1string, tmp19364, tmp19368)


tmp19370 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19369)

_ = tmp19370

tmp19371 := MakeNative1(func(__e *ControlFlow, V6312 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6308 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6309 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6310 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6311 Obj) Obj {
tmp19372 := Call1(__e, SymFn(symshen_4newpv), B6308)


let__18058 := tmp19372
_ = let__18058

tmp19373 := GCons(__e, symstring, Nil)

tmp19374 := GCons(__e, symlist, tmp19373)

tmp19375 := GCons(__e, tmp19374, Nil)

tmp19376 := GCons(__e, sym_1_1_6, tmp19375)

tmp19377 := GCons(__e, let__18058, tmp19376)

tmp19378 := Call6(__e, SymFn(symis_b), V6312, tmp19377, B6308, L6309, Key6310, C6311)


return TailCall2(__e, SymFn(symshen_4gc), B6308, tmp19378)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19379 := GValue(__e, symshen_4_dsigf_d)

tmp19380 := Call3(__e, SymFn(symshen_4assoc_1_6), symexplode, tmp19371, tmp19379)


tmp19381 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19380)

_ = tmp19381

tmp19382 := MakeNative1(func(__e *ControlFlow, V6317 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6313 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6314 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6315 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6316 Obj) Obj {
tmp19383 := GCons(__e, symsymbol, Nil)

tmp19384 := GCons(__e, sym_1_1_6, tmp19383)

tmp19385 := GCons(__e, symsymbol, tmp19384)

return TailCall6(__e, SymFn(symis_b), V6317, tmp19385, B6313, L6314, Key6315, C6316)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19386 := GValue(__e, symshen_4_dsigf_d)

tmp19387 := Call3(__e, SymFn(symshen_4assoc_1_6), symfactorise, tmp19382, tmp19386)


tmp19388 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19387)

_ = tmp19388

tmp19389 := MakeNative1(func(__e *ControlFlow, V6322 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6318 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6319 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6320 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6321 Obj) Obj {
tmp19390 := GCons(__e, symboolean, Nil)

tmp19391 := GCons(__e, sym_1_1_6, tmp19390)

return TailCall6(__e, SymFn(symis_b), V6322, tmp19391, B6318, L6319, Key6320, C6321)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19392 := GValue(__e, symshen_4_dsigf_d)

tmp19393 := Call3(__e, SymFn(symshen_4assoc_1_6), symfactorise_2, tmp19389, tmp19392)


tmp19394 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19393)

_ = tmp19394

tmp19395 := MakeNative1(func(__e *ControlFlow, V6327 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6323 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6324 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6325 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6326 Obj) Obj {
tmp19396 := GCons(__e, symsymbol, Nil)

tmp19397 := GCons(__e, sym_1_1_6, tmp19396)

return TailCall6(__e, SymFn(symis_b), V6327, tmp19397, B6323, L6324, Key6325, C6326)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19398 := GValue(__e, symshen_4_dsigf_d)

tmp19399 := Call3(__e, SymFn(symshen_4assoc_1_6), symfail, tmp19395, tmp19398)


tmp19400 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19399)

_ = tmp19400

tmp19401 := MakeNative1(func(__e *ControlFlow, V6333 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6329 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6330 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6331 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6332 Obj) Obj {
tmp19402 := Call1(__e, SymFn(symshen_4newpv), B6329)


let__18059 := tmp19402
_ = let__18059

tmp19403 := GCons(__e, let__18059, Nil)

tmp19404 := GCons(__e, sym_1_1_6, tmp19403)

tmp19405 := GCons(__e, let__18059, tmp19404)

tmp19406 := GCons(__e, let__18059, Nil)

tmp19407 := GCons(__e, sym_1_1_6, tmp19406)

tmp19408 := GCons(__e, let__18059, tmp19407)

tmp19409 := GCons(__e, tmp19408, Nil)

tmp19410 := GCons(__e, sym_1_1_6, tmp19409)

tmp19411 := GCons(__e, tmp19405, tmp19410)

tmp19412 := Call6(__e, SymFn(symis_b), V6333, tmp19411, B6329, L6330, Key6331, C6332)


return TailCall2(__e, SymFn(symshen_4gc), B6329, tmp19412)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19413 := GValue(__e, symshen_4_dsigf_d)

tmp19414 := Call3(__e, SymFn(symshen_4assoc_1_6), symfix, tmp19401, tmp19413)


tmp19415 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19414)

_ = tmp19415

tmp19416 := MakeNative1(func(__e *ControlFlow, V6338 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6334 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6335 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6336 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6337 Obj) Obj {
tmp19417 := Call1(__e, SymFn(symshen_4newpv), B6334)


let__18060 := tmp19417
_ = let__18060

tmp19418 := GCons(__e, let__18060, Nil)

tmp19419 := GCons(__e, symlazy, tmp19418)

tmp19420 := GCons(__e, tmp19419, Nil)

tmp19421 := GCons(__e, sym_1_1_6, tmp19420)

tmp19422 := GCons(__e, let__18060, tmp19421)

tmp19423 := Call6(__e, SymFn(symis_b), V6338, tmp19422, B6334, L6335, Key6336, C6337)


return TailCall2(__e, SymFn(symshen_4gc), B6334, tmp19423)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19424 := GValue(__e, symshen_4_dsigf_d)

tmp19425 := Call3(__e, SymFn(symshen_4assoc_1_6), symfreeze, tmp19416, tmp19424)


tmp19426 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19425)

_ = tmp19426

tmp19427 := MakeNative1(func(__e *ControlFlow, V6343 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6339 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6340 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6341 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6342 Obj) Obj {
tmp19428 := Call1(__e, SymFn(symshen_4newpv), B6339)


let__18061 := tmp19428
_ = let__18061

tmp19429 := Call1(__e, SymFn(symshen_4newpv), B6339)


let__18062 := tmp19429
_ = let__18062

tmp19430 := GCons(__e, let__18061, Nil)

tmp19431 := GCons(__e, sym_d, tmp19430)

tmp19432 := GCons(__e, let__18062, tmp19431)

tmp19433 := GCons(__e, let__18062, Nil)

tmp19434 := GCons(__e, sym_1_1_6, tmp19433)

tmp19435 := GCons(__e, tmp19432, tmp19434)

tmp19436 := Call6(__e, SymFn(symis_b), V6343, tmp19435, B6339, L6340, Key6341, C6342)


tmp19437 := Call2(__e, SymFn(symshen_4gc), B6339, tmp19436)


return TailCall2(__e, SymFn(symshen_4gc), B6339, tmp19437)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19438 := GValue(__e, symshen_4_dsigf_d)

tmp19439 := Call3(__e, SymFn(symshen_4assoc_1_6), symfst, tmp19427, tmp19438)


tmp19440 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19439)

_ = tmp19440

tmp19441 := MakeNative1(func(__e *ControlFlow, V6348 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6344 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6345 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6346 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6347 Obj) Obj {
tmp19442 := GCons(__e, symsymbol, Nil)

tmp19443 := GCons(__e, sym_1_1_6, tmp19442)

tmp19444 := GCons(__e, symsymbol, tmp19443)

return TailCall6(__e, SymFn(symis_b), V6348, tmp19444, B6344, L6345, Key6346, C6347)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19445 := GValue(__e, symshen_4_dsigf_d)

tmp19446 := Call3(__e, SymFn(symshen_4assoc_1_6), symgensym, tmp19441, tmp19445)


tmp19447 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19446)

_ = tmp19447

tmp19448 := MakeNative1(func(__e *ControlFlow, V6354 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6350 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6351 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6352 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6353 Obj) Obj {
tmp19449 := Call1(__e, SymFn(symshen_4newpv), B6350)


let__18063 := tmp19449
_ = let__18063

tmp19450 := GCons(__e, let__18063, Nil)

tmp19451 := GCons(__e, symlist, tmp19450)

tmp19452 := GCons(__e, symboolean, Nil)

tmp19453 := GCons(__e, sym_1_1_6, tmp19452)

tmp19454 := GCons(__e, let__18063, tmp19453)

tmp19455 := GCons(__e, tmp19454, Nil)

tmp19456 := GCons(__e, sym_1_1_6, tmp19455)

tmp19457 := GCons(__e, tmp19451, tmp19456)

tmp19458 := Call6(__e, SymFn(symis_b), V6354, tmp19457, B6350, L6351, Key6352, C6353)


return TailCall2(__e, SymFn(symshen_4gc), B6350, tmp19458)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19459 := GValue(__e, symshen_4_dsigf_d)

tmp19460 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4hds_a_2, tmp19448, tmp19459)


tmp19461 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19460)

_ = tmp19461

tmp19462 := MakeNative1(func(__e *ControlFlow, V6359 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6355 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6356 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6357 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6358 Obj) Obj {
tmp19463 := GCons(__e, symboolean, Nil)

tmp19464 := GCons(__e, sym_1_1_6, tmp19463)

tmp19465 := GCons(__e, symsymbol, tmp19464)

return TailCall6(__e, SymFn(symis_b), V6359, tmp19465, B6355, L6356, Key6357, C6358)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19466 := GValue(__e, symshen_4_dsigf_d)

tmp19467 := Call3(__e, SymFn(symshen_4assoc_1_6), symhush, tmp19462, tmp19466)


tmp19468 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19467)

_ = tmp19468

tmp19469 := MakeNative1(func(__e *ControlFlow, V6364 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6360 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6361 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6362 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6363 Obj) Obj {
tmp19470 := GCons(__e, symboolean, Nil)

tmp19471 := GCons(__e, sym_1_1_6, tmp19470)

return TailCall6(__e, SymFn(symis_b), V6364, tmp19471, B6360, L6361, Key6362, C6363)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19472 := GValue(__e, symshen_4_dsigf_d)

tmp19473 := Call3(__e, SymFn(symshen_4assoc_1_6), symhush_2, tmp19469, tmp19472)


tmp19474 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19473)

_ = tmp19474

tmp19475 := MakeNative1(func(__e *ControlFlow, V6370 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6366 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6367 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6368 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6369 Obj) Obj {
tmp19476 := Call1(__e, SymFn(symshen_4newpv), B6366)


let__18064 := tmp19476
_ = let__18064

tmp19477 := GCons(__e, let__18064, Nil)

tmp19478 := GCons(__e, symvector, tmp19477)

tmp19479 := GCons(__e, let__18064, Nil)

tmp19480 := GCons(__e, sym_1_1_6, tmp19479)

tmp19481 := GCons(__e, symnumber, tmp19480)

tmp19482 := GCons(__e, tmp19481, Nil)

tmp19483 := GCons(__e, sym_1_1_6, tmp19482)

tmp19484 := GCons(__e, tmp19478, tmp19483)

tmp19485 := Call6(__e, SymFn(symis_b), V6370, tmp19484, B6366, L6367, Key6368, C6369)


return TailCall2(__e, SymFn(symshen_4gc), B6366, tmp19485)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19486 := GValue(__e, symshen_4_dsigf_d)

tmp19487 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_5_1vector, tmp19475, tmp19486)


tmp19488 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19487)

_ = tmp19488

tmp19489 := MakeNative1(func(__e *ControlFlow, V6376 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6372 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6373 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6374 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6375 Obj) Obj {
tmp19490 := Call1(__e, SymFn(symshen_4newpv), B6372)


let__18065 := tmp19490
_ = let__18065

tmp19491 := GCons(__e, let__18065, Nil)

tmp19492 := GCons(__e, symvector, tmp19491)

tmp19493 := GCons(__e, let__18065, Nil)

tmp19494 := GCons(__e, symvector, tmp19493)

tmp19495 := GCons(__e, tmp19494, Nil)

tmp19496 := GCons(__e, sym_1_1_6, tmp19495)

tmp19497 := GCons(__e, let__18065, tmp19496)

tmp19498 := GCons(__e, tmp19497, Nil)

tmp19499 := GCons(__e, sym_1_1_6, tmp19498)

tmp19500 := GCons(__e, symnumber, tmp19499)

tmp19501 := GCons(__e, tmp19500, Nil)

tmp19502 := GCons(__e, sym_1_1_6, tmp19501)

tmp19503 := GCons(__e, tmp19492, tmp19502)

tmp19504 := Call6(__e, SymFn(symis_b), V6376, tmp19503, B6372, L6373, Key6374, C6375)


return TailCall2(__e, SymFn(symshen_4gc), B6372, tmp19504)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19505 := GValue(__e, symshen_4_dsigf_d)

tmp19506 := Call3(__e, SymFn(symshen_4assoc_1_6), symvector_1_6, tmp19489, tmp19505)


tmp19507 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19506)

_ = tmp19507

tmp19508 := MakeNative1(func(__e *ControlFlow, V6381 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6377 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6378 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6379 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6380 Obj) Obj {
tmp19509 := Call1(__e, SymFn(symshen_4newpv), B6377)


let__18066 := tmp19509
_ = let__18066

tmp19510 := GCons(__e, let__18066, Nil)

tmp19511 := GCons(__e, symvector, tmp19510)

tmp19512 := GCons(__e, tmp19511, Nil)

tmp19513 := GCons(__e, sym_1_1_6, tmp19512)

tmp19514 := GCons(__e, symnumber, tmp19513)

tmp19515 := Call6(__e, SymFn(symis_b), V6381, tmp19514, B6377, L6378, Key6379, C6380)


return TailCall2(__e, SymFn(symshen_4gc), B6377, tmp19515)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19516 := GValue(__e, symshen_4_dsigf_d)

tmp19517 := Call3(__e, SymFn(symshen_4assoc_1_6), symvector, tmp19508, tmp19516)


tmp19518 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19517)

_ = tmp19518

tmp19519 := MakeNative1(func(__e *ControlFlow, V6386 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6382 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6383 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6384 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6385 Obj) Obj {
tmp19520 := GCons(__e, symnumber, Nil)

tmp19521 := GCons(__e, sym_1_1_6, tmp19520)

tmp19522 := GCons(__e, symsymbol, tmp19521)

return TailCall6(__e, SymFn(symis_b), V6386, tmp19522, B6382, L6383, Key6384, C6385)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19523 := GValue(__e, symshen_4_dsigf_d)

tmp19524 := Call3(__e, SymFn(symshen_4assoc_1_6), symget_1time, tmp19519, tmp19523)


tmp19525 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19524)

_ = tmp19525

tmp19526 := MakeNative1(func(__e *ControlFlow, V6391 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6387 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6388 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6389 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6390 Obj) Obj {
tmp19527 := Call1(__e, SymFn(symshen_4newpv), B6387)


let__18067 := tmp19527
_ = let__18067

tmp19528 := GCons(__e, symnumber, Nil)

tmp19529 := GCons(__e, sym_1_1_6, tmp19528)

tmp19530 := GCons(__e, symnumber, tmp19529)

tmp19531 := GCons(__e, tmp19530, Nil)

tmp19532 := GCons(__e, sym_1_1_6, tmp19531)

tmp19533 := GCons(__e, let__18067, tmp19532)

tmp19534 := Call6(__e, SymFn(symis_b), V6391, tmp19533, B6387, L6388, Key6389, C6390)


return TailCall2(__e, SymFn(symshen_4gc), B6387, tmp19534)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19535 := GValue(__e, symshen_4_dsigf_d)

tmp19536 := Call3(__e, SymFn(symshen_4assoc_1_6), symhash, tmp19526, tmp19535)


tmp19537 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19536)

_ = tmp19537

tmp19538 := MakeNative1(func(__e *ControlFlow, V6396 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6392 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6393 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6394 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6395 Obj) Obj {
tmp19539 := Call1(__e, SymFn(symshen_4newpv), B6392)


let__18068 := tmp19539
_ = let__18068

tmp19540 := GCons(__e, let__18068, Nil)

tmp19541 := GCons(__e, symlist, tmp19540)

tmp19542 := GCons(__e, let__18068, Nil)

tmp19543 := GCons(__e, sym_1_1_6, tmp19542)

tmp19544 := GCons(__e, tmp19541, tmp19543)

tmp19545 := Call6(__e, SymFn(symis_b), V6396, tmp19544, B6392, L6393, Key6394, C6395)


return TailCall2(__e, SymFn(symshen_4gc), B6392, tmp19545)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19546 := GValue(__e, symshen_4_dsigf_d)

tmp19547 := Call3(__e, SymFn(symshen_4assoc_1_6), symhead, tmp19538, tmp19546)


tmp19548 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19547)

_ = tmp19548

tmp19549 := MakeNative1(func(__e *ControlFlow, V6401 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6397 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6398 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6399 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6400 Obj) Obj {
tmp19550 := Call1(__e, SymFn(symshen_4newpv), B6397)


let__18069 := tmp19550
_ = let__18069

tmp19551 := GCons(__e, let__18069, Nil)

tmp19552 := GCons(__e, symvector, tmp19551)

tmp19553 := GCons(__e, let__18069, Nil)

tmp19554 := GCons(__e, sym_1_1_6, tmp19553)

tmp19555 := GCons(__e, tmp19552, tmp19554)

tmp19556 := Call6(__e, SymFn(symis_b), V6401, tmp19555, B6397, L6398, Key6399, C6400)


return TailCall2(__e, SymFn(symshen_4gc), B6397, tmp19556)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19557 := GValue(__e, symshen_4_dsigf_d)

tmp19558 := Call3(__e, SymFn(symshen_4assoc_1_6), symhdv, tmp19549, tmp19557)


tmp19559 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19558)

_ = tmp19559

tmp19560 := MakeNative1(func(__e *ControlFlow, V6406 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6402 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6403 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6404 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6405 Obj) Obj {
tmp19561 := GCons(__e, symstring, Nil)

tmp19562 := GCons(__e, sym_1_1_6, tmp19561)

tmp19563 := GCons(__e, symstring, tmp19562)

return TailCall6(__e, SymFn(symis_b), V6406, tmp19563, B6402, L6403, Key6404, C6405)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19564 := GValue(__e, symshen_4_dsigf_d)

tmp19565 := Call3(__e, SymFn(symshen_4assoc_1_6), symhdstr, tmp19560, tmp19564)


tmp19566 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19565)

_ = tmp19566

tmp19567 := MakeNative1(func(__e *ControlFlow, V6411 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6407 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6408 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6409 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6410 Obj) Obj {
tmp19568 := Call1(__e, SymFn(symshen_4newpv), B6407)


let__18070 := tmp19568
_ = let__18070

tmp19569 := GCons(__e, let__18070, Nil)

tmp19570 := GCons(__e, sym_1_1_6, tmp19569)

tmp19571 := GCons(__e, let__18070, tmp19570)

tmp19572 := GCons(__e, tmp19571, Nil)

tmp19573 := GCons(__e, sym_1_1_6, tmp19572)

tmp19574 := GCons(__e, let__18070, tmp19573)

tmp19575 := GCons(__e, tmp19574, Nil)

tmp19576 := GCons(__e, sym_1_1_6, tmp19575)

tmp19577 := GCons(__e, symboolean, tmp19576)

tmp19578 := Call6(__e, SymFn(symis_b), V6411, tmp19577, B6407, L6408, Key6409, C6410)


return TailCall2(__e, SymFn(symshen_4gc), B6407, tmp19578)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19579 := GValue(__e, symshen_4_dsigf_d)

tmp19580 := Call3(__e, SymFn(symshen_4assoc_1_6), symif, tmp19567, tmp19579)


tmp19581 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19580)

_ = tmp19581

tmp19582 := MakeNative1(func(__e *ControlFlow, V6416 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6412 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6413 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6414 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6415 Obj) Obj {
tmp19583 := GCons(__e, symsymbol, Nil)

tmp19584 := GCons(__e, sym_1_1_6, tmp19583)

tmp19585 := GCons(__e, symsymbol, tmp19584)

return TailCall6(__e, SymFn(symis_b), V6416, tmp19585, B6412, L6413, Key6414, C6415)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19586 := GValue(__e, symshen_4_dsigf_d)

tmp19587 := Call3(__e, SymFn(symshen_4assoc_1_6), symin_1package, tmp19582, tmp19586)


tmp19588 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19587)

_ = tmp19588

tmp19589 := MakeNative1(func(__e *ControlFlow, V6421 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6417 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6418 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6419 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6420 Obj) Obj {
tmp19590 := GCons(__e, symstring, Nil)

tmp19591 := GCons(__e, sym_1_1_6, tmp19590)

return TailCall6(__e, SymFn(symis_b), V6421, tmp19591, B6417, L6418, Key6419, C6420)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19592 := GValue(__e, symshen_4_dsigf_d)

tmp19593 := Call3(__e, SymFn(symshen_4assoc_1_6), symit, tmp19589, tmp19592)


tmp19594 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19593)

_ = tmp19594

tmp19595 := MakeNative1(func(__e *ControlFlow, V6426 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6422 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6423 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6424 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6425 Obj) Obj {
tmp19596 := GCons(__e, symstring, Nil)

tmp19597 := GCons(__e, sym_1_1_6, tmp19596)

return TailCall6(__e, SymFn(symis_b), V6426, tmp19597, B6422, L6423, Key6424, C6425)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19598 := GValue(__e, symshen_4_dsigf_d)

tmp19599 := Call3(__e, SymFn(symshen_4assoc_1_6), symimplementation, tmp19595, tmp19598)


tmp19600 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19599)

_ = tmp19600

tmp19601 := MakeNative1(func(__e *ControlFlow, V6432 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6428 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6429 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6430 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6431 Obj) Obj {
tmp19602 := GCons(__e, symsymbol, Nil)

tmp19603 := GCons(__e, symlist, tmp19602)

tmp19604 := GCons(__e, symsymbol, Nil)

tmp19605 := GCons(__e, symlist, tmp19604)

tmp19606 := GCons(__e, tmp19605, Nil)

tmp19607 := GCons(__e, sym_1_1_6, tmp19606)

tmp19608 := GCons(__e, tmp19603, tmp19607)

return TailCall6(__e, SymFn(symis_b), V6432, tmp19608, B6428, L6429, Key6430, C6431)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19609 := GValue(__e, symshen_4_dsigf_d)

tmp19610 := Call3(__e, SymFn(symshen_4assoc_1_6), syminclude, tmp19601, tmp19609)


tmp19611 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19610)

_ = tmp19611

tmp19612 := MakeNative1(func(__e *ControlFlow, V6438 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6434 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6435 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6436 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6437 Obj) Obj {
tmp19613 := GCons(__e, symsymbol, Nil)

tmp19614 := GCons(__e, symlist, tmp19613)

tmp19615 := GCons(__e, symsymbol, Nil)

tmp19616 := GCons(__e, symlist, tmp19615)

tmp19617 := GCons(__e, tmp19616, Nil)

tmp19618 := GCons(__e, sym_1_1_6, tmp19617)

tmp19619 := GCons(__e, tmp19614, tmp19618)

return TailCall6(__e, SymFn(symis_b), V6438, tmp19619, B6434, L6435, Key6436, C6437)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19620 := GValue(__e, symshen_4_dsigf_d)

tmp19621 := Call3(__e, SymFn(symshen_4assoc_1_6), syminclude_1all_1but, tmp19612, tmp19620)


tmp19622 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19621)

_ = tmp19622

tmp19623 := MakeNative1(func(__e *ControlFlow, V6443 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6439 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6440 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6441 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6442 Obj) Obj {
tmp19624 := GCons(__e, symsymbol, Nil)

tmp19625 := GCons(__e, symlist, tmp19624)

tmp19626 := GCons(__e, tmp19625, Nil)

tmp19627 := GCons(__e, sym_1_1_6, tmp19626)

return TailCall6(__e, SymFn(symis_b), V6443, tmp19627, B6439, L6440, Key6441, C6442)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19628 := GValue(__e, symshen_4_dsigf_d)

tmp19629 := Call3(__e, SymFn(symshen_4assoc_1_6), symincluded, tmp19623, tmp19628)


tmp19630 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19629)

_ = tmp19630

tmp19631 := MakeNative1(func(__e *ControlFlow, V6448 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6444 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6445 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6446 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6447 Obj) Obj {
tmp19632 := GCons(__e, symnumber, Nil)

tmp19633 := GCons(__e, sym_1_1_6, tmp19632)

return TailCall6(__e, SymFn(symis_b), V6448, tmp19633, B6444, L6445, Key6446, C6447)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19634 := GValue(__e, symshen_4_dsigf_d)

tmp19635 := Call3(__e, SymFn(symshen_4assoc_1_6), syminferences, tmp19631, tmp19634)


tmp19636 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19635)

_ = tmp19636

tmp19637 := MakeNative1(func(__e *ControlFlow, V6453 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6449 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6450 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6451 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6452 Obj) Obj {
tmp19638 := Call1(__e, SymFn(symshen_4newpv), B6449)


let__18071 := tmp19638
_ = let__18071

tmp19639 := GCons(__e, symstring, Nil)

tmp19640 := GCons(__e, sym_1_1_6, tmp19639)

tmp19641 := GCons(__e, symstring, tmp19640)

tmp19642 := GCons(__e, tmp19641, Nil)

tmp19643 := GCons(__e, sym_1_1_6, tmp19642)

tmp19644 := GCons(__e, let__18071, tmp19643)

tmp19645 := Call6(__e, SymFn(symis_b), V6453, tmp19644, B6449, L6450, Key6451, C6452)


return TailCall2(__e, SymFn(symshen_4gc), B6449, tmp19645)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19646 := GValue(__e, symshen_4_dsigf_d)

tmp19647 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4insert, tmp19637, tmp19646)


tmp19648 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19647)

_ = tmp19648

tmp19649 := MakeNative1(func(__e *ControlFlow, V6458 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6454 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6455 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6456 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6457 Obj) Obj {
tmp19650 := Call1(__e, SymFn(symshen_4newpv), B6454)


let__18072 := tmp19650
_ = let__18072

tmp19651 := GCons(__e, symboolean, Nil)

tmp19652 := GCons(__e, sym_1_1_6, tmp19651)

tmp19653 := GCons(__e, let__18072, tmp19652)

tmp19654 := Call6(__e, SymFn(symis_b), V6458, tmp19653, B6454, L6455, Key6456, C6457)


return TailCall2(__e, SymFn(symshen_4gc), B6454, tmp19654)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19655 := GValue(__e, symshen_4_dsigf_d)

tmp19656 := Call3(__e, SymFn(symshen_4assoc_1_6), syminteger_2, tmp19649, tmp19655)


tmp19657 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19656)

_ = tmp19657

tmp19658 := MakeNative1(func(__e *ControlFlow, V6463 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6459 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6460 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6461 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6462 Obj) Obj {
tmp19659 := GCons(__e, symsymbol, Nil)

tmp19660 := GCons(__e, symlist, tmp19659)

tmp19661 := GCons(__e, tmp19660, Nil)

tmp19662 := GCons(__e, sym_1_1_6, tmp19661)

tmp19663 := GCons(__e, symsymbol, tmp19662)

return TailCall6(__e, SymFn(symis_b), V6463, tmp19663, B6459, L6460, Key6461, C6462)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19664 := GValue(__e, symshen_4_dsigf_d)

tmp19665 := Call3(__e, SymFn(symshen_4assoc_1_6), syminternal, tmp19658, tmp19664)


tmp19666 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19665)

_ = tmp19666

tmp19667 := MakeNative1(func(__e *ControlFlow, V6470 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6466 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6467 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6468 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6469 Obj) Obj {
tmp19668 := Call1(__e, SymFn(symshen_4newpv), B6466)


let__18073 := tmp19668
_ = let__18073

tmp19669 := GCons(__e, let__18073, Nil)

tmp19670 := GCons(__e, symlist, tmp19669)

tmp19671 := GCons(__e, let__18073, Nil)

tmp19672 := GCons(__e, symlist, tmp19671)

tmp19673 := GCons(__e, let__18073, Nil)

tmp19674 := GCons(__e, symlist, tmp19673)

tmp19675 := GCons(__e, tmp19674, Nil)

tmp19676 := GCons(__e, sym_1_1_6, tmp19675)

tmp19677 := GCons(__e, tmp19672, tmp19676)

tmp19678 := GCons(__e, tmp19677, Nil)

tmp19679 := GCons(__e, sym_1_1_6, tmp19678)

tmp19680 := GCons(__e, tmp19670, tmp19679)

tmp19681 := Call6(__e, SymFn(symis_b), V6470, tmp19680, B6466, L6467, Key6468, C6469)


return TailCall2(__e, SymFn(symshen_4gc), B6466, tmp19681)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19682 := GValue(__e, symshen_4_dsigf_d)

tmp19683 := Call3(__e, SymFn(symshen_4assoc_1_6), symintersection, tmp19667, tmp19682)


tmp19684 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19683)

_ = tmp19684

tmp19685 := MakeNative1(func(__e *ControlFlow, V6475 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6471 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6472 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6473 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6474 Obj) Obj {
tmp19686 := GCons(__e, symstring, Nil)

tmp19687 := GCons(__e, sym_1_1_6, tmp19686)

return TailCall6(__e, SymFn(symis_b), V6475, tmp19687, B6471, L6472, Key6473, C6474)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19688 := GValue(__e, symshen_4_dsigf_d)

tmp19689 := Call3(__e, SymFn(symshen_4assoc_1_6), symlanguage, tmp19685, tmp19688)


tmp19690 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19689)

_ = tmp19690

tmp19691 := MakeNative1(func(__e *ControlFlow, V6480 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6476 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6477 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6478 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6479 Obj) Obj {
tmp19692 := Call1(__e, SymFn(symshen_4newpv), B6476)


let__18074 := tmp19692
_ = let__18074

tmp19693 := GCons(__e, let__18074, Nil)

tmp19694 := GCons(__e, symlist, tmp19693)

tmp19695 := GCons(__e, symnumber, Nil)

tmp19696 := GCons(__e, sym_1_1_6, tmp19695)

tmp19697 := GCons(__e, tmp19694, tmp19696)

tmp19698 := Call6(__e, SymFn(symis_b), V6480, tmp19697, B6476, L6477, Key6478, C6479)


return TailCall2(__e, SymFn(symshen_4gc), B6476, tmp19698)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19699 := GValue(__e, symshen_4_dsigf_d)

tmp19700 := Call3(__e, SymFn(symshen_4assoc_1_6), symlength, tmp19691, tmp19699)


tmp19701 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19700)

_ = tmp19701

tmp19702 := MakeNative1(func(__e *ControlFlow, V6485 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6481 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6482 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6483 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6484 Obj) Obj {
tmp19703 := Call1(__e, SymFn(symshen_4newpv), B6481)


let__18075 := tmp19703
_ = let__18075

tmp19704 := GCons(__e, let__18075, Nil)

tmp19705 := GCons(__e, symvector, tmp19704)

tmp19706 := GCons(__e, symnumber, Nil)

tmp19707 := GCons(__e, sym_1_1_6, tmp19706)

tmp19708 := GCons(__e, tmp19705, tmp19707)

tmp19709 := Call6(__e, SymFn(symis_b), V6485, tmp19708, B6481, L6482, Key6483, C6484)


return TailCall2(__e, SymFn(symshen_4gc), B6481, tmp19709)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19710 := GValue(__e, symshen_4_dsigf_d)

tmp19711 := Call3(__e, SymFn(symshen_4assoc_1_6), symlimit, tmp19702, tmp19710)


tmp19712 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19711)

_ = tmp19712

tmp19713 := MakeNative1(func(__e *ControlFlow, V6491 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6487 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6488 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6489 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6490 Obj) Obj {
tmp19714 := GCons(__e, symin, Nil)

tmp19715 := GCons(__e, symstream, tmp19714)

tmp19716 := GCons(__e, symunit, Nil)

tmp19717 := GCons(__e, symlist, tmp19716)

tmp19718 := GCons(__e, tmp19717, Nil)

tmp19719 := GCons(__e, sym_1_1_6, tmp19718)

tmp19720 := GCons(__e, tmp19715, tmp19719)

return TailCall6(__e, SymFn(symis_b), V6491, tmp19720, B6487, L6488, Key6489, C6490)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19721 := GValue(__e, symshen_4_dsigf_d)

tmp19722 := Call3(__e, SymFn(symshen_4assoc_1_6), symlineread, tmp19713, tmp19721)


tmp19723 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19722)

_ = tmp19723

tmp19724 := MakeNative1(func(__e *ControlFlow, V6496 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6492 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6493 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6494 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6495 Obj) Obj {
tmp19725 := GCons(__e, symsymbol, Nil)

tmp19726 := GCons(__e, sym_1_1_6, tmp19725)

tmp19727 := GCons(__e, symstring, tmp19726)

return TailCall6(__e, SymFn(symis_b), V6496, tmp19727, B6492, L6493, Key6494, C6495)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19728 := GValue(__e, symshen_4_dsigf_d)

tmp19729 := Call3(__e, SymFn(symshen_4assoc_1_6), symload, tmp19724, tmp19728)


tmp19730 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19729)

_ = tmp19730

tmp19731 := MakeNative1(func(__e *ControlFlow, V6503 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6499 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6500 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6501 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6502 Obj) Obj {
tmp19732 := Call1(__e, SymFn(symshen_4newpv), B6499)


let__18076 := tmp19732
_ = let__18076

tmp19733 := Call1(__e, SymFn(symshen_4newpv), B6499)


let__18077 := tmp19733
_ = let__18077

tmp19734 := GCons(__e, let__18077, Nil)

tmp19735 := GCons(__e, sym_1_1_6, tmp19734)

tmp19736 := GCons(__e, let__18076, tmp19735)

tmp19737 := GCons(__e, let__18076, Nil)

tmp19738 := GCons(__e, symlist, tmp19737)

tmp19739 := GCons(__e, let__18077, Nil)

tmp19740 := GCons(__e, symlist, tmp19739)

tmp19741 := GCons(__e, tmp19740, Nil)

tmp19742 := GCons(__e, sym_1_1_6, tmp19741)

tmp19743 := GCons(__e, tmp19738, tmp19742)

tmp19744 := GCons(__e, tmp19743, Nil)

tmp19745 := GCons(__e, sym_1_1_6, tmp19744)

tmp19746 := GCons(__e, tmp19736, tmp19745)

tmp19747 := Call6(__e, SymFn(symis_b), V6503, tmp19746, B6499, L6500, Key6501, C6502)


tmp19748 := Call2(__e, SymFn(symshen_4gc), B6499, tmp19747)


return TailCall2(__e, SymFn(symshen_4gc), B6499, tmp19748)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19749 := GValue(__e, symshen_4_dsigf_d)

tmp19750 := Call3(__e, SymFn(symshen_4assoc_1_6), symmap, tmp19731, tmp19749)


tmp19751 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19750)

_ = tmp19751

tmp19752 := MakeNative1(func(__e *ControlFlow, V6510 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6506 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6507 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6508 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6509 Obj) Obj {
tmp19753 := Call1(__e, SymFn(symshen_4newpv), B6506)


let__18078 := tmp19753
_ = let__18078

tmp19754 := Call1(__e, SymFn(symshen_4newpv), B6506)


let__18079 := tmp19754
_ = let__18079

tmp19755 := GCons(__e, let__18079, Nil)

tmp19756 := GCons(__e, symlist, tmp19755)

tmp19757 := GCons(__e, tmp19756, Nil)

tmp19758 := GCons(__e, sym_1_1_6, tmp19757)

tmp19759 := GCons(__e, let__18078, tmp19758)

tmp19760 := GCons(__e, let__18078, Nil)

tmp19761 := GCons(__e, symlist, tmp19760)

tmp19762 := GCons(__e, let__18079, Nil)

tmp19763 := GCons(__e, symlist, tmp19762)

tmp19764 := GCons(__e, tmp19763, Nil)

tmp19765 := GCons(__e, sym_1_1_6, tmp19764)

tmp19766 := GCons(__e, tmp19761, tmp19765)

tmp19767 := GCons(__e, tmp19766, Nil)

tmp19768 := GCons(__e, sym_1_1_6, tmp19767)

tmp19769 := GCons(__e, tmp19759, tmp19768)

tmp19770 := Call6(__e, SymFn(symis_b), V6510, tmp19769, B6506, L6507, Key6508, C6509)


tmp19771 := Call2(__e, SymFn(symshen_4gc), B6506, tmp19770)


return TailCall2(__e, SymFn(symshen_4gc), B6506, tmp19771)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19772 := GValue(__e, symshen_4_dsigf_d)

tmp19773 := Call3(__e, SymFn(symshen_4assoc_1_6), symmapcan, tmp19752, tmp19772)


tmp19774 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19773)

_ = tmp19774

tmp19775 := MakeNative1(func(__e *ControlFlow, V6515 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6511 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6512 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6513 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6514 Obj) Obj {
tmp19776 := GCons(__e, symnumber, Nil)

tmp19777 := GCons(__e, sym_1_1_6, tmp19776)

tmp19778 := GCons(__e, symnumber, tmp19777)

return TailCall6(__e, SymFn(symis_b), V6515, tmp19778, B6511, L6512, Key6513, C6514)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19779 := GValue(__e, symshen_4_dsigf_d)

tmp19780 := Call3(__e, SymFn(symshen_4assoc_1_6), symmaxinferences, tmp19775, tmp19779)


tmp19781 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19780)

_ = tmp19781

tmp19782 := MakeNative1(func(__e *ControlFlow, V6520 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6516 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6517 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6518 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6519 Obj) Obj {
tmp19783 := GCons(__e, symstring, Nil)

tmp19784 := GCons(__e, sym_1_1_6, tmp19783)

tmp19785 := GCons(__e, symnumber, tmp19784)

return TailCall6(__e, SymFn(symis_b), V6520, tmp19785, B6516, L6517, Key6518, C6519)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19786 := GValue(__e, symshen_4_dsigf_d)

tmp19787 := Call3(__e, SymFn(symshen_4assoc_1_6), symn_1_6string, tmp19782, tmp19786)


tmp19788 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19787)

_ = tmp19788

tmp19789 := MakeNative1(func(__e *ControlFlow, V6525 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6521 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6522 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6523 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6524 Obj) Obj {
tmp19790 := GCons(__e, symnumber, Nil)

tmp19791 := GCons(__e, sym_1_1_6, tmp19790)

tmp19792 := GCons(__e, symnumber, tmp19791)

return TailCall6(__e, SymFn(symis_b), V6525, tmp19792, B6521, L6522, Key6523, C6524)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19793 := GValue(__e, symshen_4_dsigf_d)

tmp19794 := Call3(__e, SymFn(symshen_4assoc_1_6), symnl, tmp19789, tmp19793)


tmp19795 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19794)

_ = tmp19795

tmp19796 := MakeNative1(func(__e *ControlFlow, V6530 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6526 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6527 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6528 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6529 Obj) Obj {
tmp19797 := GCons(__e, symboolean, Nil)

tmp19798 := GCons(__e, sym_1_1_6, tmp19797)

tmp19799 := GCons(__e, symboolean, tmp19798)

return TailCall6(__e, SymFn(symis_b), V6530, tmp19799, B6526, L6527, Key6528, C6529)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19800 := GValue(__e, symshen_4_dsigf_d)

tmp19801 := Call3(__e, SymFn(symshen_4assoc_1_6), symnot, tmp19796, tmp19800)


tmp19802 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19801)

_ = tmp19802

tmp19803 := MakeNative1(func(__e *ControlFlow, V6535 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6531 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6532 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6533 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6534 Obj) Obj {
tmp19804 := Call1(__e, SymFn(symshen_4newpv), B6531)


let__18080 := tmp19804
_ = let__18080

tmp19805 := GCons(__e, let__18080, Nil)

tmp19806 := GCons(__e, symlist, tmp19805)

tmp19807 := GCons(__e, let__18080, Nil)

tmp19808 := GCons(__e, sym_1_1_6, tmp19807)

tmp19809 := GCons(__e, tmp19806, tmp19808)

tmp19810 := GCons(__e, tmp19809, Nil)

tmp19811 := GCons(__e, sym_1_1_6, tmp19810)

tmp19812 := GCons(__e, symnumber, tmp19811)

tmp19813 := Call6(__e, SymFn(symis_b), V6535, tmp19812, B6531, L6532, Key6533, C6534)


return TailCall2(__e, SymFn(symshen_4gc), B6531, tmp19813)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19814 := GValue(__e, symshen_4_dsigf_d)

tmp19815 := Call3(__e, SymFn(symshen_4assoc_1_6), symnth, tmp19803, tmp19814)


tmp19816 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19815)

_ = tmp19816

tmp19817 := MakeNative1(func(__e *ControlFlow, V6540 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6536 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6537 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6538 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6539 Obj) Obj {
tmp19818 := Call1(__e, SymFn(symshen_4newpv), B6536)


let__18081 := tmp19818
_ = let__18081

tmp19819 := GCons(__e, symboolean, Nil)

tmp19820 := GCons(__e, sym_1_1_6, tmp19819)

tmp19821 := GCons(__e, let__18081, tmp19820)

tmp19822 := Call6(__e, SymFn(symis_b), V6540, tmp19821, B6536, L6537, Key6538, C6539)


return TailCall2(__e, SymFn(symshen_4gc), B6536, tmp19822)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19823 := GValue(__e, symshen_4_dsigf_d)

tmp19824 := Call3(__e, SymFn(symshen_4assoc_1_6), symnumber_2, tmp19817, tmp19823)


tmp19825 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19824)

_ = tmp19825

tmp19826 := MakeNative1(func(__e *ControlFlow, V6545 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6541 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6542 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6543 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6544 Obj) Obj {
tmp19827 := Call1(__e, SymFn(symshen_4newpv), B6541)


let__18082 := tmp19827
_ = let__18082

tmp19828 := Call1(__e, SymFn(symshen_4newpv), B6541)


let__18083 := tmp19828
_ = let__18083

tmp19829 := GCons(__e, symnumber, Nil)

tmp19830 := GCons(__e, sym_1_1_6, tmp19829)

tmp19831 := GCons(__e, let__18083, tmp19830)

tmp19832 := GCons(__e, tmp19831, Nil)

tmp19833 := GCons(__e, sym_1_1_6, tmp19832)

tmp19834 := GCons(__e, let__18082, tmp19833)

tmp19835 := Call6(__e, SymFn(symis_b), V6545, tmp19834, B6541, L6542, Key6543, C6544)


tmp19836 := Call2(__e, SymFn(symshen_4gc), B6541, tmp19835)


return TailCall2(__e, SymFn(symshen_4gc), B6541, tmp19836)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19837 := GValue(__e, symshen_4_dsigf_d)

tmp19838 := Call3(__e, SymFn(symshen_4assoc_1_6), symoccurrences, tmp19826, tmp19837)


tmp19839 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19838)

_ = tmp19839

tmp19840 := MakeNative1(func(__e *ControlFlow, V6550 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6546 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6547 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6548 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6549 Obj) Obj {
tmp19841 := GCons(__e, symboolean, Nil)

tmp19842 := GCons(__e, sym_1_1_6, tmp19841)

tmp19843 := GCons(__e, symsymbol, tmp19842)

return TailCall6(__e, SymFn(symis_b), V6550, tmp19843, B6546, L6547, Key6548, C6549)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19844 := GValue(__e, symshen_4_dsigf_d)

tmp19845 := Call3(__e, SymFn(symshen_4assoc_1_6), symoccurs_1check, tmp19840, tmp19844)


tmp19846 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19845)

_ = tmp19846

tmp19847 := MakeNative1(func(__e *ControlFlow, V6555 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6551 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6552 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6553 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6554 Obj) Obj {
tmp19848 := GCons(__e, symboolean, Nil)

tmp19849 := GCons(__e, sym_1_1_6, tmp19848)

return TailCall6(__e, SymFn(symis_b), V6555, tmp19849, B6551, L6552, Key6553, C6554)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19850 := GValue(__e, symshen_4_dsigf_d)

tmp19851 := Call3(__e, SymFn(symshen_4assoc_1_6), symoccurs_2, tmp19847, tmp19850)


tmp19852 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19851)

_ = tmp19852

tmp19853 := MakeNative1(func(__e *ControlFlow, V6560 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6556 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6557 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6558 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6559 Obj) Obj {
tmp19854 := GCons(__e, symboolean, Nil)

tmp19855 := GCons(__e, sym_1_1_6, tmp19854)

tmp19856 := GCons(__e, symsymbol, tmp19855)

return TailCall6(__e, SymFn(symis_b), V6560, tmp19856, B6556, L6557, Key6558, C6559)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19857 := GValue(__e, symshen_4_dsigf_d)

tmp19858 := Call3(__e, SymFn(symshen_4assoc_1_6), symoptimise, tmp19853, tmp19857)


tmp19859 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19858)

_ = tmp19859

tmp19860 := MakeNative1(func(__e *ControlFlow, V6565 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6561 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6562 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6563 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6564 Obj) Obj {
tmp19861 := GCons(__e, symboolean, Nil)

tmp19862 := GCons(__e, sym_1_1_6, tmp19861)

return TailCall6(__e, SymFn(symis_b), V6565, tmp19862, B6561, L6562, Key6563, C6564)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19863 := GValue(__e, symshen_4_dsigf_d)

tmp19864 := Call3(__e, SymFn(symshen_4assoc_1_6), symoptimise_2, tmp19860, tmp19863)


tmp19865 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19864)

_ = tmp19865

tmp19866 := MakeNative1(func(__e *ControlFlow, V6570 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6566 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6567 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6568 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6569 Obj) Obj {
tmp19867 := GCons(__e, symboolean, Nil)

tmp19868 := GCons(__e, sym_1_1_6, tmp19867)

tmp19869 := GCons(__e, symboolean, tmp19868)

tmp19870 := GCons(__e, tmp19869, Nil)

tmp19871 := GCons(__e, sym_1_1_6, tmp19870)

tmp19872 := GCons(__e, symboolean, tmp19871)

return TailCall6(__e, SymFn(symis_b), V6570, tmp19872, B6566, L6567, Key6568, C6569)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19873 := GValue(__e, symshen_4_dsigf_d)

tmp19874 := Call3(__e, SymFn(symshen_4assoc_1_6), symor, tmp19866, tmp19873)


tmp19875 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19874)

_ = tmp19875

tmp19876 := MakeNative1(func(__e *ControlFlow, V6575 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6571 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6572 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6573 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6574 Obj) Obj {
tmp19877 := GCons(__e, symstring, Nil)

tmp19878 := GCons(__e, sym_1_1_6, tmp19877)

return TailCall6(__e, SymFn(symis_b), V6575, tmp19878, B6571, L6572, Key6573, C6574)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19879 := GValue(__e, symshen_4_dsigf_d)

tmp19880 := Call3(__e, SymFn(symshen_4assoc_1_6), symos, tmp19876, tmp19879)


tmp19881 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19880)

_ = tmp19881

tmp19882 := MakeNative1(func(__e *ControlFlow, V6580 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6576 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6577 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6578 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6579 Obj) Obj {
tmp19883 := GCons(__e, symboolean, Nil)

tmp19884 := GCons(__e, sym_1_1_6, tmp19883)

tmp19885 := GCons(__e, symsymbol, tmp19884)

return TailCall6(__e, SymFn(symis_b), V6580, tmp19885, B6576, L6577, Key6578, C6579)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19886 := GValue(__e, symshen_4_dsigf_d)

tmp19887 := Call3(__e, SymFn(symshen_4assoc_1_6), sympackage_2, tmp19882, tmp19886)


tmp19888 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19887)

_ = tmp19888

tmp19889 := MakeNative1(func(__e *ControlFlow, V6585 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6581 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6582 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6583 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6584 Obj) Obj {
tmp19890 := GCons(__e, symstring, Nil)

tmp19891 := GCons(__e, sym_1_1_6, tmp19890)

return TailCall6(__e, SymFn(symis_b), V6585, tmp19891, B6581, L6582, Key6583, C6584)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19892 := GValue(__e, symshen_4_dsigf_d)

tmp19893 := Call3(__e, SymFn(symshen_4assoc_1_6), symport, tmp19889, tmp19892)


tmp19894 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19893)

_ = tmp19894

tmp19895 := MakeNative1(func(__e *ControlFlow, V6590 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6586 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6587 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6588 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6589 Obj) Obj {
tmp19896 := GCons(__e, symstring, Nil)

tmp19897 := GCons(__e, sym_1_1_6, tmp19896)

return TailCall6(__e, SymFn(symis_b), V6590, tmp19897, B6586, L6587, Key6588, C6589)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19898 := GValue(__e, symshen_4_dsigf_d)

tmp19899 := Call3(__e, SymFn(symshen_4assoc_1_6), symporters, tmp19895, tmp19898)


tmp19900 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19899)

_ = tmp19900

tmp19901 := MakeNative1(func(__e *ControlFlow, V6595 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6591 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6592 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6593 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6594 Obj) Obj {
tmp19902 := GCons(__e, symstring, Nil)

tmp19903 := GCons(__e, sym_1_1_6, tmp19902)

tmp19904 := GCons(__e, symnumber, tmp19903)

tmp19905 := GCons(__e, tmp19904, Nil)

tmp19906 := GCons(__e, sym_1_1_6, tmp19905)

tmp19907 := GCons(__e, symstring, tmp19906)

return TailCall6(__e, SymFn(symis_b), V6595, tmp19907, B6591, L6592, Key6593, C6594)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19908 := GValue(__e, symshen_4_dsigf_d)

tmp19909 := Call3(__e, SymFn(symshen_4assoc_1_6), sympos, tmp19901, tmp19908)


tmp19910 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19909)

_ = tmp19910

tmp19911 := MakeNative1(func(__e *ControlFlow, V6600 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6596 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6597 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6598 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6599 Obj) Obj {
tmp19912 := GCons(__e, symout, Nil)

tmp19913 := GCons(__e, symstream, tmp19912)

tmp19914 := GCons(__e, symstring, Nil)

tmp19915 := GCons(__e, sym_1_1_6, tmp19914)

tmp19916 := GCons(__e, tmp19913, tmp19915)

tmp19917 := GCons(__e, tmp19916, Nil)

tmp19918 := GCons(__e, sym_1_1_6, tmp19917)

tmp19919 := GCons(__e, symstring, tmp19918)

return TailCall6(__e, SymFn(symis_b), V6600, tmp19919, B6596, L6597, Key6598, C6599)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19920 := GValue(__e, symshen_4_dsigf_d)

tmp19921 := Call3(__e, SymFn(symshen_4assoc_1_6), sympr, tmp19911, tmp19920)


tmp19922 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19921)

_ = tmp19922

tmp19923 := MakeNative1(func(__e *ControlFlow, V6605 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6601 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6602 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6603 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6604 Obj) Obj {
tmp19924 := Call1(__e, SymFn(symshen_4newpv), B6601)


let__18084 := tmp19924
_ = let__18084

tmp19925 := GCons(__e, let__18084, Nil)

tmp19926 := GCons(__e, sym_1_1_6, tmp19925)

tmp19927 := GCons(__e, let__18084, tmp19926)

tmp19928 := Call6(__e, SymFn(symis_b), V6605, tmp19927, B6601, L6602, Key6603, C6604)


return TailCall2(__e, SymFn(symshen_4gc), B6601, tmp19928)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19929 := GValue(__e, symshen_4_dsigf_d)

tmp19930 := Call3(__e, SymFn(symshen_4assoc_1_6), symprint, tmp19923, tmp19929)


tmp19931 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19930)

_ = tmp19931

tmp19932 := MakeNative1(func(__e *ControlFlow, V6610 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6606 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6607 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6608 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6609 Obj) Obj {
tmp19933 := GCons(__e, symsymbol, Nil)

tmp19934 := GCons(__e, sym_1_1_6, tmp19933)

tmp19935 := GCons(__e, symsymbol, tmp19934)

return TailCall6(__e, SymFn(symis_b), V6610, tmp19935, B6606, L6607, Key6608, C6609)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19936 := GValue(__e, symshen_4_dsigf_d)

tmp19937 := Call3(__e, SymFn(symshen_4assoc_1_6), symprofile, tmp19932, tmp19936)


tmp19938 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19937)

_ = tmp19938

tmp19939 := MakeNative1(func(__e *ControlFlow, V6616 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6612 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6613 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6614 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6615 Obj) Obj {
tmp19940 := GCons(__e, symsymbol, Nil)

tmp19941 := GCons(__e, symlist, tmp19940)

tmp19942 := GCons(__e, symsymbol, Nil)

tmp19943 := GCons(__e, symlist, tmp19942)

tmp19944 := GCons(__e, tmp19943, Nil)

tmp19945 := GCons(__e, sym_1_1_6, tmp19944)

tmp19946 := GCons(__e, tmp19941, tmp19945)

return TailCall6(__e, SymFn(symis_b), V6616, tmp19946, B6612, L6613, Key6614, C6615)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19947 := GValue(__e, symshen_4_dsigf_d)

tmp19948 := Call3(__e, SymFn(symshen_4assoc_1_6), sympreclude, tmp19939, tmp19947)


tmp19949 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19948)

_ = tmp19949

tmp19950 := MakeNative1(func(__e *ControlFlow, V6621 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6617 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6618 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6619 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6620 Obj) Obj {
tmp19951 := GCons(__e, symstring, Nil)

tmp19952 := GCons(__e, sym_1_1_6, tmp19951)

tmp19953 := GCons(__e, symstring, tmp19952)

return TailCall6(__e, SymFn(symis_b), V6621, tmp19953, B6617, L6618, Key6619, C6620)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19954 := GValue(__e, symshen_4_dsigf_d)

tmp19955 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4proc_1nl, tmp19950, tmp19954)


tmp19956 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19955)

_ = tmp19956

tmp19957 := MakeNative1(func(__e *ControlFlow, V6626 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6622 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6623 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6624 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6625 Obj) Obj {
tmp19958 := GCons(__e, symnumber, Nil)

tmp19959 := GCons(__e, sym_d, tmp19958)

tmp19960 := GCons(__e, symsymbol, tmp19959)

tmp19961 := GCons(__e, tmp19960, Nil)

tmp19962 := GCons(__e, sym_1_1_6, tmp19961)

tmp19963 := GCons(__e, symsymbol, tmp19962)

return TailCall6(__e, SymFn(symis_b), V6626, tmp19963, B6622, L6623, Key6624, C6625)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19964 := GValue(__e, symshen_4_dsigf_d)

tmp19965 := Call3(__e, SymFn(symshen_4assoc_1_6), symprofile_1results, tmp19957, tmp19964)


tmp19966 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19965)

_ = tmp19966

tmp19967 := MakeNative1(func(__e *ControlFlow, V6631 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6627 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6628 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6629 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6630 Obj) Obj {
tmp19968 := Call1(__e, SymFn(symshen_4newpv), B6627)


let__18085 := tmp19968
_ = let__18085

tmp19969 := GCons(__e, let__18085, Nil)

tmp19970 := GCons(__e, sym_1_1_6, tmp19969)

tmp19971 := GCons(__e, let__18085, tmp19970)

tmp19972 := Call6(__e, SymFn(symis_b), V6631, tmp19971, B6627, L6628, Key6629, C6630)


return TailCall2(__e, SymFn(symshen_4gc), B6627, tmp19972)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19973 := GValue(__e, symshen_4_dsigf_d)

tmp19974 := Call3(__e, SymFn(symshen_4assoc_1_6), symprotect, tmp19967, tmp19973)


tmp19975 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19974)

_ = tmp19975

tmp19976 := MakeNative1(func(__e *ControlFlow, V6637 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6633 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6634 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6635 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6636 Obj) Obj {
tmp19977 := GCons(__e, symsymbol, Nil)

tmp19978 := GCons(__e, symlist, tmp19977)

tmp19979 := GCons(__e, symsymbol, Nil)

tmp19980 := GCons(__e, symlist, tmp19979)

tmp19981 := GCons(__e, tmp19980, Nil)

tmp19982 := GCons(__e, sym_1_1_6, tmp19981)

tmp19983 := GCons(__e, tmp19978, tmp19982)

return TailCall6(__e, SymFn(symis_b), V6637, tmp19983, B6633, L6634, Key6635, C6636)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19984 := GValue(__e, symshen_4_dsigf_d)

tmp19985 := Call3(__e, SymFn(symshen_4assoc_1_6), sympreclude_1all_1but, tmp19976, tmp19984)


tmp19986 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19985)

_ = tmp19986

tmp19987 := MakeNative1(func(__e *ControlFlow, V6642 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6638 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6639 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6640 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6641 Obj) Obj {
tmp19988 := GCons(__e, symout, Nil)

tmp19989 := GCons(__e, symstream, tmp19988)

tmp19990 := GCons(__e, symstring, Nil)

tmp19991 := GCons(__e, sym_1_1_6, tmp19990)

tmp19992 := GCons(__e, tmp19989, tmp19991)

tmp19993 := GCons(__e, tmp19992, Nil)

tmp19994 := GCons(__e, sym_1_1_6, tmp19993)

tmp19995 := GCons(__e, symstring, tmp19994)

return TailCall6(__e, SymFn(symis_b), V6642, tmp19995, B6638, L6639, Key6640, C6641)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp19996 := GValue(__e, symshen_4_dsigf_d)

tmp19997 := Call3(__e, SymFn(symshen_4assoc_1_6), symshen_4prhush, tmp19987, tmp19996)


tmp19998 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp19997)

_ = tmp19998

tmp19999 := MakeNative1(func(__e *ControlFlow, V6647 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6643 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6644 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6645 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6646 Obj) Obj {
tmp20000 := GCons(__e, symnumber, Nil)

tmp20001 := GCons(__e, sym_1_1_6, tmp20000)

tmp20002 := GCons(__e, symnumber, tmp20001)

return TailCall6(__e, SymFn(symis_b), V6647, tmp20002, B6643, L6644, Key6645, C6646)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20003 := GValue(__e, symshen_4_dsigf_d)

tmp20004 := Call3(__e, SymFn(symshen_4assoc_1_6), symprolog_1memory, tmp19999, tmp20003)


tmp20005 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20004)

_ = tmp20005

tmp20006 := MakeNative1(func(__e *ControlFlow, V6652 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6648 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6649 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6650 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6651 Obj) Obj {
tmp20007 := GCons(__e, symunit, Nil)

tmp20008 := GCons(__e, symlist, tmp20007)

tmp20009 := GCons(__e, tmp20008, Nil)

tmp20010 := GCons(__e, sym_1_1_6, tmp20009)

tmp20011 := GCons(__e, symsymbol, tmp20010)

return TailCall6(__e, SymFn(symis_b), V6652, tmp20011, B6648, L6649, Key6650, C6651)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20012 := GValue(__e, symshen_4_dsigf_d)

tmp20013 := Call3(__e, SymFn(symshen_4assoc_1_6), symps, tmp20006, tmp20012)


tmp20014 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20013)

_ = tmp20014

tmp20015 := MakeNative1(func(__e *ControlFlow, V6657 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6653 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6654 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6655 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6656 Obj) Obj {
tmp20016 := GCons(__e, symin, Nil)

tmp20017 := GCons(__e, symstream, tmp20016)

tmp20018 := GCons(__e, symunit, Nil)

tmp20019 := GCons(__e, sym_1_1_6, tmp20018)

tmp20020 := GCons(__e, tmp20017, tmp20019)

return TailCall6(__e, SymFn(symis_b), V6657, tmp20020, B6653, L6654, Key6655, C6656)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20021 := GValue(__e, symshen_4_dsigf_d)

tmp20022 := Call3(__e, SymFn(symshen_4assoc_1_6), symread, tmp20015, tmp20021)


tmp20023 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20022)

_ = tmp20023

tmp20024 := MakeNative1(func(__e *ControlFlow, V6662 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6658 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6659 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6660 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6661 Obj) Obj {
tmp20025 := GCons(__e, symin, Nil)

tmp20026 := GCons(__e, symstream, tmp20025)

tmp20027 := GCons(__e, symstring, Nil)

tmp20028 := GCons(__e, sym_1_1_6, tmp20027)

tmp20029 := GCons(__e, tmp20026, tmp20028)

return TailCall6(__e, SymFn(symis_b), V6662, tmp20029, B6658, L6659, Key6660, C6661)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20030 := GValue(__e, symshen_4_dsigf_d)

tmp20031 := Call3(__e, SymFn(symshen_4assoc_1_6), symread_1unit_1string, tmp20024, tmp20030)


tmp20032 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20031)

_ = tmp20032

tmp20033 := MakeNative1(func(__e *ControlFlow, V6667 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6663 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6664 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6665 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6666 Obj) Obj {
tmp20034 := GCons(__e, symin, Nil)

tmp20035 := GCons(__e, symstream, tmp20034)

tmp20036 := GCons(__e, symnumber, Nil)

tmp20037 := GCons(__e, sym_1_1_6, tmp20036)

tmp20038 := GCons(__e, tmp20035, tmp20037)

return TailCall6(__e, SymFn(symis_b), V6667, tmp20038, B6663, L6664, Key6665, C6666)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20039 := GValue(__e, symshen_4_dsigf_d)

tmp20040 := Call3(__e, SymFn(symshen_4assoc_1_6), symread_1byte, tmp20033, tmp20039)


tmp20041 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20040)

_ = tmp20041

tmp20042 := MakeNative1(func(__e *ControlFlow, V6672 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6668 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6669 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6670 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6671 Obj) Obj {
tmp20043 := GCons(__e, symnumber, Nil)

tmp20044 := GCons(__e, symlist, tmp20043)

tmp20045 := GCons(__e, tmp20044, Nil)

tmp20046 := GCons(__e, sym_1_1_6, tmp20045)

tmp20047 := GCons(__e, symstring, tmp20046)

return TailCall6(__e, SymFn(symis_b), V6672, tmp20047, B6668, L6669, Key6670, C6671)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20048 := GValue(__e, symshen_4_dsigf_d)

tmp20049 := Call3(__e, SymFn(symshen_4assoc_1_6), symread_1file_1as_1bytelist, tmp20042, tmp20048)


tmp20050 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20049)

_ = tmp20050

tmp20051 := MakeNative1(func(__e *ControlFlow, V6677 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6673 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6674 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6675 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6676 Obj) Obj {
tmp20052 := GCons(__e, symstring, Nil)

tmp20053 := GCons(__e, sym_1_1_6, tmp20052)

tmp20054 := GCons(__e, symstring, tmp20053)

return TailCall6(__e, SymFn(symis_b), V6677, tmp20054, B6673, L6674, Key6675, C6676)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20055 := GValue(__e, symshen_4_dsigf_d)

tmp20056 := Call3(__e, SymFn(symshen_4assoc_1_6), symread_1file_1as_1string, tmp20051, tmp20055)


tmp20057 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20056)

_ = tmp20057

tmp20058 := MakeNative1(func(__e *ControlFlow, V6682 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6678 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6679 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6680 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6681 Obj) Obj {
tmp20059 := GCons(__e, symunit, Nil)

tmp20060 := GCons(__e, symlist, tmp20059)

tmp20061 := GCons(__e, tmp20060, Nil)

tmp20062 := GCons(__e, sym_1_1_6, tmp20061)

tmp20063 := GCons(__e, symstring, tmp20062)

return TailCall6(__e, SymFn(symis_b), V6682, tmp20063, B6678, L6679, Key6680, C6681)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20064 := GValue(__e, symshen_4_dsigf_d)

tmp20065 := Call3(__e, SymFn(symshen_4assoc_1_6), symread_1file, tmp20058, tmp20064)


tmp20066 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20065)

_ = tmp20066

tmp20067 := MakeNative1(func(__e *ControlFlow, V6687 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6683 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6684 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6685 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6686 Obj) Obj {
tmp20068 := GCons(__e, symunit, Nil)

tmp20069 := GCons(__e, symlist, tmp20068)

tmp20070 := GCons(__e, tmp20069, Nil)

tmp20071 := GCons(__e, sym_1_1_6, tmp20070)

tmp20072 := GCons(__e, symstring, tmp20071)

return TailCall6(__e, SymFn(symis_b), V6687, tmp20072, B6683, L6684, Key6685, C6686)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20073 := GValue(__e, symshen_4_dsigf_d)

tmp20074 := Call3(__e, SymFn(symshen_4assoc_1_6), symread_1from_1string, tmp20067, tmp20073)


tmp20075 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20074)

_ = tmp20075

tmp20076 := MakeNative1(func(__e *ControlFlow, V6692 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6688 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6689 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6690 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6691 Obj) Obj {
tmp20077 := GCons(__e, symunit, Nil)

tmp20078 := GCons(__e, symlist, tmp20077)

tmp20079 := GCons(__e, tmp20078, Nil)

tmp20080 := GCons(__e, sym_1_1_6, tmp20079)

tmp20081 := GCons(__e, symstring, tmp20080)

return TailCall6(__e, SymFn(symis_b), V6692, tmp20081, B6688, L6689, Key6690, C6691)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20082 := GValue(__e, symshen_4_dsigf_d)

tmp20083 := Call3(__e, SymFn(symshen_4assoc_1_6), symread_1from_1string_1unprocessed, tmp20076, tmp20082)


tmp20084 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20083)

_ = tmp20084

tmp20085 := MakeNative1(func(__e *ControlFlow, V6697 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6693 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6694 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6695 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6696 Obj) Obj {
tmp20086 := GCons(__e, symstring, Nil)

tmp20087 := GCons(__e, sym_1_1_6, tmp20086)

return TailCall6(__e, SymFn(symis_b), V6697, tmp20087, B6693, L6694, Key6695, C6696)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20088 := GValue(__e, symshen_4_dsigf_d)

tmp20089 := Call3(__e, SymFn(symshen_4assoc_1_6), symrelease, tmp20085, tmp20088)


tmp20090 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20089)

_ = tmp20090

tmp20091 := MakeNative1(func(__e *ControlFlow, V6703 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6699 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6700 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6701 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6702 Obj) Obj {
tmp20092 := Call1(__e, SymFn(symshen_4newpv), B6699)


let__18086 := tmp20092
_ = let__18086

tmp20093 := GCons(__e, let__18086, Nil)

tmp20094 := GCons(__e, symlist, tmp20093)

tmp20095 := GCons(__e, let__18086, Nil)

tmp20096 := GCons(__e, symlist, tmp20095)

tmp20097 := GCons(__e, tmp20096, Nil)

tmp20098 := GCons(__e, sym_1_1_6, tmp20097)

tmp20099 := GCons(__e, tmp20094, tmp20098)

tmp20100 := GCons(__e, tmp20099, Nil)

tmp20101 := GCons(__e, sym_1_1_6, tmp20100)

tmp20102 := GCons(__e, let__18086, tmp20101)

tmp20103 := Call6(__e, SymFn(symis_b), V6703, tmp20102, B6699, L6700, Key6701, C6702)


return TailCall2(__e, SymFn(symshen_4gc), B6699, tmp20103)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20104 := GValue(__e, symshen_4_dsigf_d)

tmp20105 := Call3(__e, SymFn(symshen_4assoc_1_6), symremove, tmp20091, tmp20104)


tmp20106 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20105)

_ = tmp20106

tmp20107 := MakeNative1(func(__e *ControlFlow, V6709 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6705 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6706 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6707 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6708 Obj) Obj {
tmp20108 := Call1(__e, SymFn(symshen_4newpv), B6705)


let__18087 := tmp20108
_ = let__18087

tmp20109 := GCons(__e, let__18087, Nil)

tmp20110 := GCons(__e, symlist, tmp20109)

tmp20111 := GCons(__e, let__18087, Nil)

tmp20112 := GCons(__e, symlist, tmp20111)

tmp20113 := GCons(__e, tmp20112, Nil)

tmp20114 := GCons(__e, sym_1_1_6, tmp20113)

tmp20115 := GCons(__e, tmp20110, tmp20114)

tmp20116 := Call6(__e, SymFn(symis_b), V6709, tmp20115, B6705, L6706, Key6707, C6708)


return TailCall2(__e, SymFn(symshen_4gc), B6705, tmp20116)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20117 := GValue(__e, symshen_4_dsigf_d)

tmp20118 := Call3(__e, SymFn(symshen_4assoc_1_6), symreverse, tmp20107, tmp20117)


tmp20119 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20118)

_ = tmp20119

tmp20120 := MakeNative1(func(__e *ControlFlow, V6714 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6710 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6711 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6712 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6713 Obj) Obj {
tmp20121 := Call1(__e, SymFn(symshen_4newpv), B6710)


let__18088 := tmp20121
_ = let__18088

tmp20122 := GCons(__e, let__18088, Nil)

tmp20123 := GCons(__e, sym_1_1_6, tmp20122)

tmp20124 := GCons(__e, symstring, tmp20123)

tmp20125 := Call6(__e, SymFn(symis_b), V6714, tmp20124, B6710, L6711, Key6712, C6713)


return TailCall2(__e, SymFn(symshen_4gc), B6710, tmp20125)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20126 := GValue(__e, symshen_4_dsigf_d)

tmp20127 := Call3(__e, SymFn(symshen_4assoc_1_6), symsimple_1error, tmp20120, tmp20126)


tmp20128 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20127)

_ = tmp20128

tmp20129 := MakeNative1(func(__e *ControlFlow, V6719 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6715 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6716 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6717 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6718 Obj) Obj {
tmp20130 := Call1(__e, SymFn(symshen_4newpv), B6715)


let__18089 := tmp20130
_ = let__18089

tmp20131 := Call1(__e, SymFn(symshen_4newpv), B6715)


let__18090 := tmp20131
_ = let__18090

tmp20132 := GCons(__e, let__18090, Nil)

tmp20133 := GCons(__e, sym_d, tmp20132)

tmp20134 := GCons(__e, let__18089, tmp20133)

tmp20135 := GCons(__e, let__18090, Nil)

tmp20136 := GCons(__e, sym_1_1_6, tmp20135)

tmp20137 := GCons(__e, tmp20134, tmp20136)

tmp20138 := Call6(__e, SymFn(symis_b), V6719, tmp20137, B6715, L6716, Key6717, C6718)


tmp20139 := Call2(__e, SymFn(symshen_4gc), B6715, tmp20138)


return TailCall2(__e, SymFn(symshen_4gc), B6715, tmp20139)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20140 := GValue(__e, symshen_4_dsigf_d)

tmp20141 := Call3(__e, SymFn(symshen_4assoc_1_6), symsnd, tmp20129, tmp20140)


tmp20142 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20141)

_ = tmp20142

tmp20143 := MakeNative1(func(__e *ControlFlow, V6724 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6720 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6721 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6722 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6723 Obj) Obj {
tmp20144 := GCons(__e, symsymbol, Nil)

tmp20145 := GCons(__e, sym_1_1_6, tmp20144)

tmp20146 := GCons(__e, symnumber, tmp20145)

tmp20147 := GCons(__e, tmp20146, Nil)

tmp20148 := GCons(__e, sym_1_1_6, tmp20147)

tmp20149 := GCons(__e, symsymbol, tmp20148)

return TailCall6(__e, SymFn(symis_b), V6724, tmp20149, B6720, L6721, Key6722, C6723)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20150 := GValue(__e, symshen_4_dsigf_d)

tmp20151 := Call3(__e, SymFn(symshen_4assoc_1_6), symspecialise, tmp20143, tmp20150)


tmp20152 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20151)

_ = tmp20152

tmp20153 := MakeNative1(func(__e *ControlFlow, V6729 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6725 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6726 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6727 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6728 Obj) Obj {
tmp20154 := GCons(__e, symboolean, Nil)

tmp20155 := GCons(__e, sym_1_1_6, tmp20154)

tmp20156 := GCons(__e, symsymbol, tmp20155)

return TailCall6(__e, SymFn(symis_b), V6729, tmp20156, B6725, L6726, Key6727, C6728)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20157 := GValue(__e, symshen_4_dsigf_d)

tmp20158 := Call3(__e, SymFn(symshen_4assoc_1_6), symspy, tmp20153, tmp20157)


tmp20159 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20158)

_ = tmp20159

tmp20160 := MakeNative1(func(__e *ControlFlow, V6734 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6730 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6731 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6732 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6733 Obj) Obj {
tmp20161 := GCons(__e, symboolean, Nil)

tmp20162 := GCons(__e, sym_1_1_6, tmp20161)

return TailCall6(__e, SymFn(symis_b), V6734, tmp20162, B6730, L6731, Key6732, C6733)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20163 := GValue(__e, symshen_4_dsigf_d)

tmp20164 := Call3(__e, SymFn(symshen_4assoc_1_6), symspy_2, tmp20160, tmp20163)


tmp20165 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20164)

_ = tmp20165

tmp20166 := MakeNative1(func(__e *ControlFlow, V6739 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6735 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6736 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6737 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6738 Obj) Obj {
tmp20167 := GCons(__e, symboolean, Nil)

tmp20168 := GCons(__e, sym_1_1_6, tmp20167)

tmp20169 := GCons(__e, symsymbol, tmp20168)

return TailCall6(__e, SymFn(symis_b), V6739, tmp20169, B6735, L6736, Key6737, C6738)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20170 := GValue(__e, symshen_4_dsigf_d)

tmp20171 := Call3(__e, SymFn(symshen_4assoc_1_6), symstep, tmp20166, tmp20170)


tmp20172 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20171)

_ = tmp20172

tmp20173 := MakeNative1(func(__e *ControlFlow, V6744 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6740 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6741 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6742 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6743 Obj) Obj {
tmp20174 := GCons(__e, symboolean, Nil)

tmp20175 := GCons(__e, sym_1_1_6, tmp20174)

return TailCall6(__e, SymFn(symis_b), V6744, tmp20175, B6740, L6741, Key6742, C6743)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20176 := GValue(__e, symshen_4_dsigf_d)

tmp20177 := Call3(__e, SymFn(symshen_4assoc_1_6), symstep_2, tmp20173, tmp20176)


tmp20178 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20177)

_ = tmp20178

tmp20179 := MakeNative1(func(__e *ControlFlow, V6749 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6745 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6746 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6747 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6748 Obj) Obj {
tmp20180 := GCons(__e, symin, Nil)

tmp20181 := GCons(__e, symstream, tmp20180)

tmp20182 := GCons(__e, tmp20181, Nil)

tmp20183 := GCons(__e, sym_1_1_6, tmp20182)

return TailCall6(__e, SymFn(symis_b), V6749, tmp20183, B6745, L6746, Key6747, C6748)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20184 := GValue(__e, symshen_4_dsigf_d)

tmp20185 := Call3(__e, SymFn(symshen_4assoc_1_6), symstinput, tmp20179, tmp20184)


tmp20186 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20185)

_ = tmp20186

tmp20187 := MakeNative1(func(__e *ControlFlow, V6754 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6750 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6751 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6752 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6753 Obj) Obj {
tmp20188 := GCons(__e, symout, Nil)

tmp20189 := GCons(__e, symstream, tmp20188)

tmp20190 := GCons(__e, tmp20189, Nil)

tmp20191 := GCons(__e, sym_1_1_6, tmp20190)

return TailCall6(__e, SymFn(symis_b), V6754, tmp20191, B6750, L6751, Key6752, C6753)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20192 := GValue(__e, symshen_4_dsigf_d)

tmp20193 := Call3(__e, SymFn(symshen_4assoc_1_6), symsterror, tmp20187, tmp20192)


tmp20194 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20193)

_ = tmp20194

tmp20195 := MakeNative1(func(__e *ControlFlow, V6759 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6755 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6756 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6757 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6758 Obj) Obj {
tmp20196 := GCons(__e, symout, Nil)

tmp20197 := GCons(__e, symstream, tmp20196)

tmp20198 := GCons(__e, tmp20197, Nil)

tmp20199 := GCons(__e, sym_1_1_6, tmp20198)

return TailCall6(__e, SymFn(symis_b), V6759, tmp20199, B6755, L6756, Key6757, C6758)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20200 := GValue(__e, symshen_4_dsigf_d)

tmp20201 := Call3(__e, SymFn(symshen_4assoc_1_6), symstoutput, tmp20195, tmp20200)


tmp20202 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20201)

_ = tmp20202

tmp20203 := MakeNative1(func(__e *ControlFlow, V6764 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6760 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6761 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6762 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6763 Obj) Obj {
tmp20204 := Call1(__e, SymFn(symshen_4newpv), B6760)


let__18091 := tmp20204
_ = let__18091

tmp20205 := GCons(__e, symboolean, Nil)

tmp20206 := GCons(__e, sym_1_1_6, tmp20205)

tmp20207 := GCons(__e, let__18091, tmp20206)

tmp20208 := Call6(__e, SymFn(symis_b), V6764, tmp20207, B6760, L6761, Key6762, C6763)


return TailCall2(__e, SymFn(symshen_4gc), B6760, tmp20208)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20209 := GValue(__e, symshen_4_dsigf_d)

tmp20210 := Call3(__e, SymFn(symshen_4assoc_1_6), symstring_2, tmp20203, tmp20209)


tmp20211 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20210)

_ = tmp20211

tmp20212 := MakeNative1(func(__e *ControlFlow, V6769 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6765 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6766 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6767 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6768 Obj) Obj {
tmp20213 := Call1(__e, SymFn(symshen_4newpv), B6765)


let__18092 := tmp20213
_ = let__18092

tmp20214 := GCons(__e, symstring, Nil)

tmp20215 := GCons(__e, sym_1_1_6, tmp20214)

tmp20216 := GCons(__e, let__18092, tmp20215)

tmp20217 := Call6(__e, SymFn(symis_b), V6769, tmp20216, B6765, L6766, Key6767, C6768)


return TailCall2(__e, SymFn(symshen_4gc), B6765, tmp20217)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20218 := GValue(__e, symshen_4_dsigf_d)

tmp20219 := Call3(__e, SymFn(symshen_4assoc_1_6), symstr, tmp20212, tmp20218)


tmp20220 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20219)

_ = tmp20220

tmp20221 := MakeNative1(func(__e *ControlFlow, V6774 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6770 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6771 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6772 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6773 Obj) Obj {
tmp20222 := GCons(__e, symnumber, Nil)

tmp20223 := GCons(__e, sym_1_1_6, tmp20222)

tmp20224 := GCons(__e, symstring, tmp20223)

return TailCall6(__e, SymFn(symis_b), V6774, tmp20224, B6770, L6771, Key6772, C6773)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20225 := GValue(__e, symshen_4_dsigf_d)

tmp20226 := Call3(__e, SymFn(symshen_4assoc_1_6), symstring_1_6n, tmp20221, tmp20225)


tmp20227 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20226)

_ = tmp20227

tmp20228 := MakeNative1(func(__e *ControlFlow, V6779 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6775 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6776 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6777 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6778 Obj) Obj {
tmp20229 := GCons(__e, symsymbol, Nil)

tmp20230 := GCons(__e, sym_1_1_6, tmp20229)

tmp20231 := GCons(__e, symstring, tmp20230)

return TailCall6(__e, SymFn(symis_b), V6779, tmp20231, B6775, L6776, Key6777, C6778)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20232 := GValue(__e, symshen_4_dsigf_d)

tmp20233 := Call3(__e, SymFn(symshen_4assoc_1_6), symstring_1_6symbol, tmp20228, tmp20232)


tmp20234 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20233)

_ = tmp20234

tmp20235 := MakeNative1(func(__e *ControlFlow, V6784 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6780 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6781 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6782 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6783 Obj) Obj {
tmp20236 := GCons(__e, symnumber, Nil)

tmp20237 := GCons(__e, symlist, tmp20236)

tmp20238 := GCons(__e, symnumber, Nil)

tmp20239 := GCons(__e, sym_1_1_6, tmp20238)

tmp20240 := GCons(__e, tmp20237, tmp20239)

return TailCall6(__e, SymFn(symis_b), V6784, tmp20240, B6780, L6781, Key6782, C6783)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20241 := GValue(__e, symshen_4_dsigf_d)

tmp20242 := Call3(__e, SymFn(symshen_4assoc_1_6), symsum, tmp20235, tmp20241)


tmp20243 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20242)

_ = tmp20243

tmp20244 := MakeNative1(func(__e *ControlFlow, V6789 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6785 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6786 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6787 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6788 Obj) Obj {
tmp20245 := Call1(__e, SymFn(symshen_4newpv), B6785)


let__18093 := tmp20245
_ = let__18093

tmp20246 := GCons(__e, symboolean, Nil)

tmp20247 := GCons(__e, sym_1_1_6, tmp20246)

tmp20248 := GCons(__e, let__18093, tmp20247)

tmp20249 := Call6(__e, SymFn(symis_b), V6789, tmp20248, B6785, L6786, Key6787, C6788)


return TailCall2(__e, SymFn(symshen_4gc), B6785, tmp20249)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20250 := GValue(__e, symshen_4_dsigf_d)

tmp20251 := Call3(__e, SymFn(symshen_4assoc_1_6), symsymbol_2, tmp20244, tmp20250)


tmp20252 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20251)

_ = tmp20252

tmp20253 := MakeNative1(func(__e *ControlFlow, V6794 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6790 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6791 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6792 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6793 Obj) Obj {
tmp20254 := GCons(__e, symsymbol, Nil)

tmp20255 := GCons(__e, sym_1_1_6, tmp20254)

tmp20256 := GCons(__e, symsymbol, tmp20255)

return TailCall6(__e, SymFn(symis_b), V6794, tmp20256, B6790, L6791, Key6792, C6793)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20257 := GValue(__e, symshen_4_dsigf_d)

tmp20258 := Call3(__e, SymFn(symshen_4assoc_1_6), symsystemf, tmp20253, tmp20257)


tmp20259 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20258)

_ = tmp20259

tmp20260 := MakeNative1(func(__e *ControlFlow, V6799 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6795 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6796 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6797 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6798 Obj) Obj {
tmp20261 := GCons(__e, symboolean, Nil)

tmp20262 := GCons(__e, sym_1_1_6, tmp20261)

return TailCall6(__e, SymFn(symis_b), V6799, tmp20262, B6795, L6796, Key6797, C6798)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20263 := GValue(__e, symshen_4_dsigf_d)

tmp20264 := Call3(__e, SymFn(symshen_4assoc_1_6), symsystem_1S_2, tmp20260, tmp20263)


tmp20265 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20264)

_ = tmp20265

tmp20266 := MakeNative1(func(__e *ControlFlow, V6805 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6801 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6802 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6803 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6804 Obj) Obj {
tmp20267 := Call1(__e, SymFn(symshen_4newpv), B6801)


let__18094 := tmp20267
_ = let__18094

tmp20268 := GCons(__e, let__18094, Nil)

tmp20269 := GCons(__e, symlist, tmp20268)

tmp20270 := GCons(__e, let__18094, Nil)

tmp20271 := GCons(__e, symlist, tmp20270)

tmp20272 := GCons(__e, tmp20271, Nil)

tmp20273 := GCons(__e, sym_1_1_6, tmp20272)

tmp20274 := GCons(__e, tmp20269, tmp20273)

tmp20275 := Call6(__e, SymFn(symis_b), V6805, tmp20274, B6801, L6802, Key6803, C6804)


return TailCall2(__e, SymFn(symshen_4gc), B6801, tmp20275)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20276 := GValue(__e, symshen_4_dsigf_d)

tmp20277 := Call3(__e, SymFn(symshen_4assoc_1_6), symtail, tmp20266, tmp20276)


tmp20278 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20277)

_ = tmp20278

tmp20279 := MakeNative1(func(__e *ControlFlow, V6810 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6806 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6807 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6808 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6809 Obj) Obj {
tmp20280 := GCons(__e, symstring, Nil)

tmp20281 := GCons(__e, sym_1_1_6, tmp20280)

tmp20282 := GCons(__e, symstring, tmp20281)

return TailCall6(__e, SymFn(symis_b), V6810, tmp20282, B6806, L6807, Key6808, C6809)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20283 := GValue(__e, symshen_4_dsigf_d)

tmp20284 := Call3(__e, SymFn(symshen_4assoc_1_6), symtlstr, tmp20279, tmp20283)


tmp20285 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20284)

_ = tmp20285

tmp20286 := MakeNative1(func(__e *ControlFlow, V6816 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6812 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6813 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6814 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6815 Obj) Obj {
tmp20287 := Call1(__e, SymFn(symshen_4newpv), B6812)


let__18095 := tmp20287
_ = let__18095

tmp20288 := GCons(__e, let__18095, Nil)

tmp20289 := GCons(__e, symvector, tmp20288)

tmp20290 := GCons(__e, let__18095, Nil)

tmp20291 := GCons(__e, symvector, tmp20290)

tmp20292 := GCons(__e, tmp20291, Nil)

tmp20293 := GCons(__e, sym_1_1_6, tmp20292)

tmp20294 := GCons(__e, tmp20289, tmp20293)

tmp20295 := Call6(__e, SymFn(symis_b), V6816, tmp20294, B6812, L6813, Key6814, C6815)


return TailCall2(__e, SymFn(symshen_4gc), B6812, tmp20295)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20296 := GValue(__e, symshen_4_dsigf_d)

tmp20297 := Call3(__e, SymFn(symshen_4assoc_1_6), symtlv, tmp20286, tmp20296)


tmp20298 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20297)

_ = tmp20298

tmp20299 := MakeNative1(func(__e *ControlFlow, V6821 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6817 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6818 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6819 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6820 Obj) Obj {
tmp20300 := GCons(__e, symboolean, Nil)

tmp20301 := GCons(__e, sym_1_1_6, tmp20300)

tmp20302 := GCons(__e, symsymbol, tmp20301)

return TailCall6(__e, SymFn(symis_b), V6821, tmp20302, B6817, L6818, Key6819, C6820)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20303 := GValue(__e, symshen_4_dsigf_d)

tmp20304 := Call3(__e, SymFn(symshen_4assoc_1_6), symtc, tmp20299, tmp20303)


tmp20305 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20304)

_ = tmp20305

tmp20306 := MakeNative1(func(__e *ControlFlow, V6826 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6822 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6823 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6824 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6825 Obj) Obj {
tmp20307 := GCons(__e, symboolean, Nil)

tmp20308 := GCons(__e, sym_1_1_6, tmp20307)

return TailCall6(__e, SymFn(symis_b), V6826, tmp20308, B6822, L6823, Key6824, C6825)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20309 := GValue(__e, symshen_4_dsigf_d)

tmp20310 := Call3(__e, SymFn(symshen_4assoc_1_6), symtc_2, tmp20306, tmp20309)


tmp20311 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20310)

_ = tmp20311

tmp20312 := MakeNative1(func(__e *ControlFlow, V6831 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6827 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6828 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6829 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6830 Obj) Obj {
tmp20313 := Call1(__e, SymFn(symshen_4newpv), B6827)


let__18096 := tmp20313
_ = let__18096

tmp20314 := GCons(__e, let__18096, Nil)

tmp20315 := GCons(__e, symlazy, tmp20314)

tmp20316 := GCons(__e, let__18096, Nil)

tmp20317 := GCons(__e, sym_1_1_6, tmp20316)

tmp20318 := GCons(__e, tmp20315, tmp20317)

tmp20319 := Call6(__e, SymFn(symis_b), V6831, tmp20318, B6827, L6828, Key6829, C6830)


return TailCall2(__e, SymFn(symshen_4gc), B6827, tmp20319)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20320 := GValue(__e, symshen_4_dsigf_d)

tmp20321 := Call3(__e, SymFn(symshen_4assoc_1_6), symthaw, tmp20312, tmp20320)


tmp20322 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20321)

_ = tmp20322

tmp20323 := MakeNative1(func(__e *ControlFlow, V6836 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6832 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6833 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6834 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6835 Obj) Obj {
tmp20324 := GCons(__e, symsymbol, Nil)

tmp20325 := GCons(__e, sym_1_1_6, tmp20324)

tmp20326 := GCons(__e, symsymbol, tmp20325)

return TailCall6(__e, SymFn(symis_b), V6836, tmp20326, B6832, L6833, Key6834, C6835)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20327 := GValue(__e, symshen_4_dsigf_d)

tmp20328 := Call3(__e, SymFn(symshen_4assoc_1_6), symtrack, tmp20323, tmp20327)


tmp20329 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20328)

_ = tmp20329

tmp20330 := MakeNative1(func(__e *ControlFlow, V6841 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6837 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6838 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6839 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6840 Obj) Obj {
tmp20331 := GCons(__e, symsymbol, Nil)

tmp20332 := GCons(__e, symlist, tmp20331)

tmp20333 := GCons(__e, tmp20332, Nil)

tmp20334 := GCons(__e, sym_1_1_6, tmp20333)

return TailCall6(__e, SymFn(symis_b), V6841, tmp20334, B6837, L6838, Key6839, C6840)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20335 := GValue(__e, symshen_4_dsigf_d)

tmp20336 := Call3(__e, SymFn(symshen_4assoc_1_6), symtracked, tmp20330, tmp20335)


tmp20337 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20336)

_ = tmp20337

tmp20338 := MakeNative1(func(__e *ControlFlow, V6846 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6842 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6843 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6844 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6845 Obj) Obj {
tmp20339 := Call1(__e, SymFn(symshen_4newpv), B6842)


let__18097 := tmp20339
_ = let__18097

tmp20340 := GCons(__e, let__18097, Nil)

tmp20341 := GCons(__e, sym_1_1_6, tmp20340)

tmp20342 := GCons(__e, symexception, tmp20341)

tmp20343 := GCons(__e, let__18097, Nil)

tmp20344 := GCons(__e, sym_1_1_6, tmp20343)

tmp20345 := GCons(__e, tmp20342, tmp20344)

tmp20346 := GCons(__e, tmp20345, Nil)

tmp20347 := GCons(__e, sym_1_1_6, tmp20346)

tmp20348 := GCons(__e, let__18097, tmp20347)

tmp20349 := Call6(__e, SymFn(symis_b), V6846, tmp20348, B6842, L6843, Key6844, C6845)


return TailCall2(__e, SymFn(symshen_4gc), B6842, tmp20349)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20350 := GValue(__e, symshen_4_dsigf_d)

tmp20351 := Call3(__e, SymFn(symshen_4assoc_1_6), symtrap_1error, tmp20338, tmp20350)


tmp20352 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20351)

_ = tmp20352

tmp20353 := MakeNative1(func(__e *ControlFlow, V6851 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6847 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6848 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6849 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6850 Obj) Obj {
tmp20354 := Call1(__e, SymFn(symshen_4newpv), B6847)


let__18098 := tmp20354
_ = let__18098

tmp20355 := GCons(__e, symboolean, Nil)

tmp20356 := GCons(__e, sym_1_1_6, tmp20355)

tmp20357 := GCons(__e, let__18098, tmp20356)

tmp20358 := Call6(__e, SymFn(symis_b), V6851, tmp20357, B6847, L6848, Key6849, C6850)


return TailCall2(__e, SymFn(symshen_4gc), B6847, tmp20358)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20359 := GValue(__e, symshen_4_dsigf_d)

tmp20360 := Call3(__e, SymFn(symshen_4assoc_1_6), symtuple_2, tmp20353, tmp20359)


tmp20361 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20360)

_ = tmp20361

tmp20362 := MakeNative1(func(__e *ControlFlow, V6856 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6852 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6853 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6854 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6855 Obj) Obj {
tmp20363 := GCons(__e, symstring, Nil)

tmp20364 := GCons(__e, symlist, tmp20363)

tmp20365 := GCons(__e, tmp20364, Nil)

tmp20366 := GCons(__e, sym_1_1_6, tmp20365)

tmp20367 := GCons(__e, symstring, tmp20366)

return TailCall6(__e, SymFn(symis_b), V6856, tmp20367, B6852, L6853, Key6854, C6855)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20368 := GValue(__e, symshen_4_dsigf_d)

tmp20369 := Call3(__e, SymFn(symshen_4assoc_1_6), symunabsolute, tmp20362, tmp20368)


tmp20370 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20369)

_ = tmp20370

tmp20371 := MakeNative1(func(__e *ControlFlow, V6861 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6857 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6858 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6859 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6860 Obj) Obj {
tmp20372 := GCons(__e, symsymbol, Nil)

tmp20373 := GCons(__e, sym_1_1_6, tmp20372)

tmp20374 := GCons(__e, symsymbol, tmp20373)

return TailCall6(__e, SymFn(symis_b), V6861, tmp20374, B6857, L6858, Key6859, C6860)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20375 := GValue(__e, symshen_4_dsigf_d)

tmp20376 := Call3(__e, SymFn(symshen_4assoc_1_6), symundefmacro, tmp20371, tmp20375)


tmp20377 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20376)

_ = tmp20377

tmp20378 := MakeNative1(func(__e *ControlFlow, V6868 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6864 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6865 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6866 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6867 Obj) Obj {
tmp20379 := Call1(__e, SymFn(symshen_4newpv), B6864)


let__18099 := tmp20379
_ = let__18099

tmp20380 := GCons(__e, let__18099, Nil)

tmp20381 := GCons(__e, symlist, tmp20380)

tmp20382 := GCons(__e, let__18099, Nil)

tmp20383 := GCons(__e, symlist, tmp20382)

tmp20384 := GCons(__e, let__18099, Nil)

tmp20385 := GCons(__e, symlist, tmp20384)

tmp20386 := GCons(__e, tmp20385, Nil)

tmp20387 := GCons(__e, sym_1_1_6, tmp20386)

tmp20388 := GCons(__e, tmp20383, tmp20387)

tmp20389 := GCons(__e, tmp20388, Nil)

tmp20390 := GCons(__e, sym_1_1_6, tmp20389)

tmp20391 := GCons(__e, tmp20381, tmp20390)

tmp20392 := Call6(__e, SymFn(symis_b), V6868, tmp20391, B6864, L6865, Key6866, C6867)


return TailCall2(__e, SymFn(symshen_4gc), B6864, tmp20392)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20393 := GValue(__e, symshen_4_dsigf_d)

tmp20394 := Call3(__e, SymFn(symshen_4assoc_1_6), symunion, tmp20378, tmp20393)


tmp20395 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20394)

_ = tmp20395

tmp20396 := MakeNative1(func(__e *ControlFlow, V6873 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6869 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6870 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6871 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6872 Obj) Obj {
tmp20397 := GCons(__e, symsymbol, Nil)

tmp20398 := GCons(__e, sym_1_1_6, tmp20397)

tmp20399 := GCons(__e, symsymbol, tmp20398)

return TailCall6(__e, SymFn(symis_b), V6873, tmp20399, B6869, L6870, Key6871, C6872)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20400 := GValue(__e, symshen_4_dsigf_d)

tmp20401 := Call3(__e, SymFn(symshen_4assoc_1_6), symunprofile, tmp20396, tmp20400)


tmp20402 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20401)

_ = tmp20402

tmp20403 := MakeNative1(func(__e *ControlFlow, V6878 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6874 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6875 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6876 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6877 Obj) Obj {
tmp20404 := GCons(__e, symsymbol, Nil)

tmp20405 := GCons(__e, sym_1_1_6, tmp20404)

tmp20406 := GCons(__e, symsymbol, tmp20405)

return TailCall6(__e, SymFn(symis_b), V6878, tmp20406, B6874, L6875, Key6876, C6877)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20407 := GValue(__e, symshen_4_dsigf_d)

tmp20408 := Call3(__e, SymFn(symshen_4assoc_1_6), symuntrack, tmp20403, tmp20407)


tmp20409 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20408)

_ = tmp20409

tmp20410 := MakeNative1(func(__e *ControlFlow, V6883 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6879 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6880 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6881 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6882 Obj) Obj {
tmp20411 := GCons(__e, symsymbol, Nil)

tmp20412 := GCons(__e, symlist, tmp20411)

tmp20413 := GCons(__e, tmp20412, Nil)

tmp20414 := GCons(__e, sym_1_1_6, tmp20413)

return TailCall6(__e, SymFn(symis_b), V6883, tmp20414, B6879, L6880, Key6881, C6882)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20415 := GValue(__e, symshen_4_dsigf_d)

tmp20416 := Call3(__e, SymFn(symshen_4assoc_1_6), symuserdefs, tmp20410, tmp20415)


tmp20417 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20416)

_ = tmp20417

tmp20418 := MakeNative1(func(__e *ControlFlow, V6888 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6884 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6885 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6886 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6887 Obj) Obj {
tmp20419 := Call1(__e, SymFn(symshen_4newpv), B6884)


let__18100 := tmp20419
_ = let__18100

tmp20420 := GCons(__e, symboolean, Nil)

tmp20421 := GCons(__e, sym_1_1_6, tmp20420)

tmp20422 := GCons(__e, let__18100, tmp20421)

tmp20423 := Call6(__e, SymFn(symis_b), V6888, tmp20422, B6884, L6885, Key6886, C6887)


return TailCall2(__e, SymFn(symshen_4gc), B6884, tmp20423)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20424 := GValue(__e, symshen_4_dsigf_d)

tmp20425 := Call3(__e, SymFn(symshen_4assoc_1_6), symvariable_2, tmp20418, tmp20424)


tmp20426 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20425)

_ = tmp20426

tmp20427 := MakeNative1(func(__e *ControlFlow, V6893 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6889 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6890 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6891 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6892 Obj) Obj {
tmp20428 := Call1(__e, SymFn(symshen_4newpv), B6889)


let__18101 := tmp20428
_ = let__18101

tmp20429 := GCons(__e, symboolean, Nil)

tmp20430 := GCons(__e, sym_1_1_6, tmp20429)

tmp20431 := GCons(__e, let__18101, tmp20430)

tmp20432 := Call6(__e, SymFn(symis_b), V6893, tmp20431, B6889, L6890, Key6891, C6892)


return TailCall2(__e, SymFn(symshen_4gc), B6889, tmp20432)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20433 := GValue(__e, symshen_4_dsigf_d)

tmp20434 := Call3(__e, SymFn(symshen_4assoc_1_6), symvector_2, tmp20427, tmp20433)


tmp20435 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20434)

_ = tmp20435

tmp20436 := MakeNative1(func(__e *ControlFlow, V6898 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6894 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6895 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6896 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6897 Obj) Obj {
tmp20437 := GCons(__e, symstring, Nil)

tmp20438 := GCons(__e, sym_1_1_6, tmp20437)

return TailCall6(__e, SymFn(symis_b), V6898, tmp20438, B6894, L6895, Key6896, C6897)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20439 := GValue(__e, symshen_4_dsigf_d)

tmp20440 := Call3(__e, SymFn(symshen_4assoc_1_6), symversion, tmp20436, tmp20439)


tmp20441 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20440)

_ = tmp20441

tmp20442 := MakeNative1(func(__e *ControlFlow, V6903 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6899 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6900 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6901 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6902 Obj) Obj {
tmp20443 := Call1(__e, SymFn(symshen_4newpv), B6899)


let__18102 := tmp20443
_ = let__18102

tmp20444 := GCons(__e, let__18102, Nil)

tmp20445 := GCons(__e, sym_1_1_6, tmp20444)

tmp20446 := GCons(__e, let__18102, tmp20445)

tmp20447 := GCons(__e, tmp20446, Nil)

tmp20448 := GCons(__e, sym_1_1_6, tmp20447)

tmp20449 := GCons(__e, symstring, tmp20448)

tmp20450 := Call6(__e, SymFn(symis_b), V6903, tmp20449, B6899, L6900, Key6901, C6902)


return TailCall2(__e, SymFn(symshen_4gc), B6899, tmp20450)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20451 := GValue(__e, symshen_4_dsigf_d)

tmp20452 := Call3(__e, SymFn(symshen_4assoc_1_6), symwrite_1to_1file, tmp20442, tmp20451)


tmp20453 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20452)

_ = tmp20453

tmp20454 := MakeNative1(func(__e *ControlFlow, V6908 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6904 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6905 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6906 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6907 Obj) Obj {
tmp20455 := GCons(__e, symout, Nil)

tmp20456 := GCons(__e, symstream, tmp20455)

tmp20457 := GCons(__e, symnumber, Nil)

tmp20458 := GCons(__e, sym_1_1_6, tmp20457)

tmp20459 := GCons(__e, tmp20456, tmp20458)

tmp20460 := GCons(__e, tmp20459, Nil)

tmp20461 := GCons(__e, sym_1_1_6, tmp20460)

tmp20462 := GCons(__e, symnumber, tmp20461)

return TailCall6(__e, SymFn(symis_b), V6908, tmp20462, B6904, L6905, Key6906, C6907)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20463 := GValue(__e, symshen_4_dsigf_d)

tmp20464 := Call3(__e, SymFn(symshen_4assoc_1_6), symwrite_1byte, tmp20454, tmp20463)


tmp20465 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20464)

_ = tmp20465

tmp20466 := MakeNative1(func(__e *ControlFlow, V6913 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6909 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6910 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6911 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6912 Obj) Obj {
tmp20467 := GCons(__e, symout, Nil)

tmp20468 := GCons(__e, symstream, tmp20467)

tmp20469 := GCons(__e, symstring, Nil)

tmp20470 := GCons(__e, sym_1_1_6, tmp20469)

tmp20471 := GCons(__e, tmp20468, tmp20470)

tmp20472 := GCons(__e, tmp20471, Nil)

tmp20473 := GCons(__e, sym_1_1_6, tmp20472)

tmp20474 := GCons(__e, symstring, tmp20473)

return TailCall6(__e, SymFn(symis_b), V6913, tmp20474, B6909, L6910, Key6911, C6912)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20475 := GValue(__e, symshen_4_dsigf_d)

tmp20476 := Call3(__e, SymFn(symshen_4assoc_1_6), symwrite_1string, tmp20466, tmp20475)


tmp20477 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20476)

_ = tmp20477

tmp20478 := MakeNative1(func(__e *ControlFlow, V6918 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6914 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6915 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6916 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6917 Obj) Obj {
tmp20479 := GCons(__e, symboolean, Nil)

tmp20480 := GCons(__e, sym_1_1_6, tmp20479)

tmp20481 := GCons(__e, symstring, tmp20480)

return TailCall6(__e, SymFn(symis_b), V6918, tmp20481, B6914, L6915, Key6916, C6917)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20482 := GValue(__e, symshen_4_dsigf_d)

tmp20483 := Call3(__e, SymFn(symshen_4assoc_1_6), symy_1or_1n_2, tmp20478, tmp20482)


tmp20484 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20483)

_ = tmp20484

tmp20485 := MakeNative1(func(__e *ControlFlow, V6923 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6919 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6920 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6921 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6922 Obj) Obj {
tmp20486 := GCons(__e, symboolean, Nil)

tmp20487 := GCons(__e, sym_1_1_6, tmp20486)

tmp20488 := GCons(__e, symnumber, tmp20487)

tmp20489 := GCons(__e, tmp20488, Nil)

tmp20490 := GCons(__e, sym_1_1_6, tmp20489)

tmp20491 := GCons(__e, symnumber, tmp20490)

return TailCall6(__e, SymFn(symis_b), V6923, tmp20491, B6919, L6920, Key6921, C6922)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20492 := GValue(__e, symshen_4_dsigf_d)

tmp20493 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_6, tmp20485, tmp20492)


tmp20494 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20493)

_ = tmp20494

tmp20495 := MakeNative1(func(__e *ControlFlow, V6928 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6924 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6925 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6926 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6927 Obj) Obj {
tmp20496 := GCons(__e, symboolean, Nil)

tmp20497 := GCons(__e, sym_1_1_6, tmp20496)

tmp20498 := GCons(__e, symnumber, tmp20497)

tmp20499 := GCons(__e, tmp20498, Nil)

tmp20500 := GCons(__e, sym_1_1_6, tmp20499)

tmp20501 := GCons(__e, symnumber, tmp20500)

return TailCall6(__e, SymFn(symis_b), V6928, tmp20501, B6924, L6925, Key6926, C6927)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20502 := GValue(__e, symshen_4_dsigf_d)

tmp20503 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_5, tmp20495, tmp20502)


tmp20504 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20503)

_ = tmp20504

tmp20505 := MakeNative1(func(__e *ControlFlow, V6933 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6929 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6930 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6931 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6932 Obj) Obj {
tmp20506 := GCons(__e, symboolean, Nil)

tmp20507 := GCons(__e, sym_1_1_6, tmp20506)

tmp20508 := GCons(__e, symnumber, tmp20507)

tmp20509 := GCons(__e, tmp20508, Nil)

tmp20510 := GCons(__e, sym_1_1_6, tmp20509)

tmp20511 := GCons(__e, symnumber, tmp20510)

return TailCall6(__e, SymFn(symis_b), V6933, tmp20511, B6929, L6930, Key6931, C6932)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20512 := GValue(__e, symshen_4_dsigf_d)

tmp20513 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_6_a, tmp20505, tmp20512)


tmp20514 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20513)

_ = tmp20514

tmp20515 := MakeNative1(func(__e *ControlFlow, V6938 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6934 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6935 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6936 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6937 Obj) Obj {
tmp20516 := GCons(__e, symboolean, Nil)

tmp20517 := GCons(__e, sym_1_1_6, tmp20516)

tmp20518 := GCons(__e, symnumber, tmp20517)

tmp20519 := GCons(__e, tmp20518, Nil)

tmp20520 := GCons(__e, sym_1_1_6, tmp20519)

tmp20521 := GCons(__e, symnumber, tmp20520)

return TailCall6(__e, SymFn(symis_b), V6938, tmp20521, B6934, L6935, Key6936, C6937)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20522 := GValue(__e, symshen_4_dsigf_d)

tmp20523 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_5_a, tmp20515, tmp20522)


tmp20524 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20523)

_ = tmp20524

tmp20525 := MakeNative1(func(__e *ControlFlow, V6943 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6939 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6940 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6941 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6942 Obj) Obj {
tmp20526 := Call1(__e, SymFn(symshen_4newpv), B6939)


let__18103 := tmp20526
_ = let__18103

tmp20527 := GCons(__e, symboolean, Nil)

tmp20528 := GCons(__e, sym_1_1_6, tmp20527)

tmp20529 := GCons(__e, let__18103, tmp20528)

tmp20530 := GCons(__e, tmp20529, Nil)

tmp20531 := GCons(__e, sym_1_1_6, tmp20530)

tmp20532 := GCons(__e, let__18103, tmp20531)

tmp20533 := Call6(__e, SymFn(symis_b), V6943, tmp20532, B6939, L6940, Key6941, C6942)


return TailCall2(__e, SymFn(symshen_4gc), B6939, tmp20533)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20534 := GValue(__e, symshen_4_dsigf_d)

tmp20535 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_a, tmp20525, tmp20534)


tmp20536 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20535)

_ = tmp20536

tmp20537 := MakeNative1(func(__e *ControlFlow, V6948 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6944 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6945 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6946 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6947 Obj) Obj {
tmp20538 := GCons(__e, symnumber, Nil)

tmp20539 := GCons(__e, sym_1_1_6, tmp20538)

tmp20540 := GCons(__e, symnumber, tmp20539)

tmp20541 := GCons(__e, tmp20540, Nil)

tmp20542 := GCons(__e, sym_1_1_6, tmp20541)

tmp20543 := GCons(__e, symnumber, tmp20542)

return TailCall6(__e, SymFn(symis_b), V6948, tmp20543, B6944, L6945, Key6946, C6947)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20544 := GValue(__e, symshen_4_dsigf_d)

tmp20545 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_7, tmp20537, tmp20544)


tmp20546 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20545)

_ = tmp20546

tmp20547 := MakeNative1(func(__e *ControlFlow, V6953 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6949 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6950 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6951 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6952 Obj) Obj {
tmp20548 := GCons(__e, symnumber, Nil)

tmp20549 := GCons(__e, sym_1_1_6, tmp20548)

tmp20550 := GCons(__e, symnumber, tmp20549)

tmp20551 := GCons(__e, tmp20550, Nil)

tmp20552 := GCons(__e, sym_1_1_6, tmp20551)

tmp20553 := GCons(__e, symnumber, tmp20552)

return TailCall6(__e, SymFn(symis_b), V6953, tmp20553, B6949, L6950, Key6951, C6952)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20554 := GValue(__e, symshen_4_dsigf_d)

tmp20555 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_c, tmp20547, tmp20554)


tmp20556 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20555)

_ = tmp20556

tmp20557 := MakeNative1(func(__e *ControlFlow, V6958 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6954 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6955 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6956 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6957 Obj) Obj {
tmp20558 := GCons(__e, symnumber, Nil)

tmp20559 := GCons(__e, sym_1_1_6, tmp20558)

tmp20560 := GCons(__e, symnumber, tmp20559)

tmp20561 := GCons(__e, tmp20560, Nil)

tmp20562 := GCons(__e, sym_1_1_6, tmp20561)

tmp20563 := GCons(__e, symnumber, tmp20562)

return TailCall6(__e, SymFn(symis_b), V6958, tmp20563, B6954, L6955, Key6956, C6957)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20564 := GValue(__e, symshen_4_dsigf_d)

tmp20565 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_1, tmp20557, tmp20564)


tmp20566 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20565)

_ = tmp20566

tmp20567 := MakeNative1(func(__e *ControlFlow, V6963 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6959 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6960 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6961 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6962 Obj) Obj {
tmp20568 := GCons(__e, symnumber, Nil)

tmp20569 := GCons(__e, sym_1_1_6, tmp20568)

tmp20570 := GCons(__e, symnumber, tmp20569)

tmp20571 := GCons(__e, tmp20570, Nil)

tmp20572 := GCons(__e, sym_1_1_6, tmp20571)

tmp20573 := GCons(__e, symnumber, tmp20572)

return TailCall6(__e, SymFn(symis_b), V6963, tmp20573, B6959, L6960, Key6961, C6962)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20574 := GValue(__e, symshen_4_dsigf_d)

tmp20575 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_d, tmp20567, tmp20574)


tmp20576 := PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20575)

_ = tmp20576

tmp20577 := MakeNative1(func(__e *ControlFlow, V6968 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, B6964 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, L6965 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Key6966 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, C6967 Obj) Obj {
tmp20578 := Call1(__e, SymFn(symshen_4newpv), B6964)


let__18104 := tmp20578
_ = let__18104

tmp20579 := Call1(__e, SymFn(symshen_4newpv), B6964)


let__18105 := tmp20579
_ = let__18105

tmp20580 := GCons(__e, symboolean, Nil)

tmp20581 := GCons(__e, sym_1_1_6, tmp20580)

tmp20582 := GCons(__e, let__18105, tmp20581)

tmp20583 := GCons(__e, tmp20582, Nil)

tmp20584 := GCons(__e, sym_1_1_6, tmp20583)

tmp20585 := GCons(__e, let__18104, tmp20584)

tmp20586 := Call6(__e, SymFn(symis_b), V6968, tmp20585, B6964, L6965, Key6966, C6967)


tmp20587 := Call2(__e, SymFn(symshen_4gc), B6964, tmp20586)


return TailCall2(__e, SymFn(symshen_4gc), B6964, tmp20587)


panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20588 := GValue(__e, symshen_4_dsigf_d)

tmp20589 := Call3(__e, SymFn(symshen_4assoc_1_6), sym_a_a, tmp20577, tmp20588)


return PrimGuard2(__e, symset, PrimSet, symshen_4_dsigf_d, tmp20589)


panic("unreachable")
})

tmp20590 := Call2(__e, ns2_1set, symshen_4initialise_1signedfuncs, tmp18871)


_ = tmp20590

tmp20591 := MakeNative0(func(__e *ControlFlow) Obj {
tmp20592 := MakeNative1(func(__e *ControlFlow, Y954 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4tuple), Y954)
panic("unreachable")
})

tmp20593 := GCons(__e, symshen_4tuple, tmp20592)

tmp20594 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20593)


_ = tmp20594

tmp20595 := MakeNative1(func(__e *ControlFlow, Y955 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4pvar), Y955)
panic("unreachable")
})

tmp20596 := GCons(__e, symshen_4pvar, tmp20595)

tmp20597 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20596)


_ = tmp20597

tmp20598 := MakeNative1(func(__e *ControlFlow, Y956 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4dictionary), Y956)
panic("unreachable")
})

tmp20599 := GCons(__e, symshen_4dictionary, tmp20598)

tmp20600 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20599)


_ = tmp20600

tmp20601 := MakeNative1(func(__e *ControlFlow, Y957 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4print_1prolog_1vector), Y957)
panic("unreachable")
})

tmp20602 := GCons(__e, symshen_4print_1prolog_1vector, tmp20601)

tmp20603 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20602)


_ = tmp20603

tmp20604 := MakeNative1(func(__e *ControlFlow, Y958 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4print_1freshterm), Y958)
panic("unreachable")
})

tmp20605 := GCons(__e, symshen_4print_1freshterm, tmp20604)

tmp20606 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20605)


_ = tmp20606

tmp20607 := MakeNative1(func(__e *ControlFlow, Y959 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4printF), Y959)
panic("unreachable")
})

tmp20608 := GCons(__e, symshen_4printF, tmp20607)

tmp20609 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20608)


_ = tmp20609

tmp20610 := MakeNative1(func(__e *ControlFlow, Y960 Obj) Obj {
return TailCall1(__e, SymFn(symabsolute), Y960)
panic("unreachable")
})

tmp20611 := GCons(__e, symabsolute, tmp20610)

tmp20612 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20611)


_ = tmp20612

tmp20613 := MakeNative1(func(__e *ControlFlow, Y961 Obj) Obj {
return GVectorP(__e, Y961)
panic("unreachable")
})

tmp20614 := GCons(__e, symabsvector_2, tmp20613)

tmp20615 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20614)


_ = tmp20615

tmp20616 := MakeNative1(func(__e *ControlFlow, Y962 Obj) Obj {
return PrimGuard1(__e, symabsvector, PrimAbsvector, Y962)
panic("unreachable")
})

tmp20617 := GCons(__e, symabsvector, tmp20616)

tmp20618 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20617)


_ = tmp20618

tmp20619 := MakeNative1(func(__e *ControlFlow, Y963 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y964 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y965 Obj) Obj {
return GVecSet(__e, Y963, Y964, Y965)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20620 := GCons(__e, symaddress_1_6, tmp20619)

tmp20621 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20620)


_ = tmp20621

tmp20622 := MakeNative1(func(__e *ControlFlow, Y966 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y967 Obj) Obj {
return TailCall2(__e, SymFn(symadjoin), Y966, Y967)
panic("unreachable")
})
panic("unreachable")
})

tmp20623 := GCons(__e, symadjoin, tmp20622)

tmp20624 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20623)


_ = tmp20624

tmp20625 := MakeNative1(func(__e *ControlFlow, Y968 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y969 Obj) Obj {
if True == Y968 {
return Y969
} else {
return False
}
panic("unreachable")
})
panic("unreachable")
})

tmp20627 := GCons(__e, symand, tmp20625)

tmp20628 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20627)


_ = tmp20628

tmp20629 := MakeNative1(func(__e *ControlFlow, Y970 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y971 Obj) Obj {
return TailCall2(__e, SymFn(symappend), Y970, Y971)
panic("unreachable")
})
panic("unreachable")
})

tmp20630 := GCons(__e, symappend, tmp20629)

tmp20631 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20630)


_ = tmp20631

tmp20632 := MakeNative1(func(__e *ControlFlow, Y972 Obj) Obj {
return TailCall1(__e, SymFn(symarity), Y972)
panic("unreachable")
})

tmp20633 := GCons(__e, symarity, tmp20632)

tmp20634 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20633)


_ = tmp20634

tmp20635 := MakeNative1(func(__e *ControlFlow, Y973 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y974 Obj) Obj {
return TailCall2(__e, SymFn(symassoc), Y973, Y974)
panic("unreachable")
})
panic("unreachable")
})

tmp20636 := GCons(__e, symassoc, tmp20635)

tmp20637 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20636)


_ = tmp20637

tmp20638 := MakeNative1(func(__e *ControlFlow, Y975 Obj) Obj {
return TailCall1(__e, SymFn(symatom_2), Y975)
panic("unreachable")
})

tmp20639 := GCons(__e, symatom_2, tmp20638)

tmp20640 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20639)


_ = tmp20640

tmp20641 := MakeNative1(func(__e *ControlFlow, Y976 Obj) Obj {
return TailCall1(__e, SymFn(symboolean_2), Y976)
panic("unreachable")
})

tmp20642 := GCons(__e, symboolean_2, tmp20641)

tmp20643 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20642)


_ = tmp20643

tmp20644 := MakeNative1(func(__e *ControlFlow, Y977 Obj) Obj {
return TailCall1(__e, SymFn(symbootstrap), Y977)
panic("unreachable")
})

tmp20645 := GCons(__e, symbootstrap, tmp20644)

tmp20646 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20645)


_ = tmp20646

tmp20647 := MakeNative1(func(__e *ControlFlow, Y978 Obj) Obj {
return TailCall1(__e, SymFn(symbound_2), Y978)
panic("unreachable")
})

tmp20648 := GCons(__e, symbound_2, tmp20647)

tmp20649 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20648)


_ = tmp20649

tmp20650 := MakeNative1(func(__e *ControlFlow, Y979 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y980 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y981 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y982 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y983 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y984 Obj) Obj {
return TailCall6(__e, SymFn(symbind), Y979, Y980, Y981, Y982, Y983, Y984)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20651 := GCons(__e, symbind, tmp20650)

tmp20652 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20651)


_ = tmp20652

tmp20653 := MakeNative1(func(__e *ControlFlow, Y985 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y986 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y987 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y988 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y989 Obj) Obj {
return TailCall5(__e, SymFn(symcall), Y985, Y986, Y987, Y988, Y989)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20654 := GCons(__e, symcall, tmp20653)

tmp20655 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20654)


_ = tmp20655

tmp20656 := MakeNative1(func(__e *ControlFlow, Y990 Obj) Obj {
return TailCall1(__e, SymFn(symcd), Y990)
panic("unreachable")
})

tmp20657 := GCons(__e, symcd, tmp20656)

tmp20658 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20657)


_ = tmp20658

tmp20659 := MakeNative1(func(__e *ControlFlow, Y991 Obj) Obj {
return TailCall1(__e, SymFn(symchar_1stream_2), Y991)
panic("unreachable")
})

tmp20660 := GCons(__e, symchar_1stream_2, tmp20659)

tmp20661 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20660)


_ = tmp20661

tmp20662 := MakeNative1(func(__e *ControlFlow, Y992 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y993 Obj) Obj {
return TailCall2(__e, SymFn(symcompile), Y992, Y993)
panic("unreachable")
})
panic("unreachable")
})

tmp20663 := GCons(__e, symcompile, tmp20662)

tmp20664 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20663)


_ = tmp20664

tmp20665 := MakeNative1(func(__e *ControlFlow, Y994 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y995 Obj) Obj {
return TailCall2(__e, SymFn(symconcat), Y994, Y995)
panic("unreachable")
})
panic("unreachable")
})

tmp20666 := GCons(__e, symconcat, tmp20665)

tmp20667 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20666)


_ = tmp20667

tmp20668 := MakeNative1(func(__e *ControlFlow, Y996 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y997 Obj) Obj {
return GCons(__e, Y996, Y997)
panic("unreachable")
})
panic("unreachable")
})

tmp20669 := GCons(__e, symcons, tmp20668)

tmp20670 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20669)


_ = tmp20670

tmp20671 := MakeNative1(func(__e *ControlFlow, Y998 Obj) Obj {
return GConsP(__e, Y998)
panic("unreachable")
})

tmp20672 := GCons(__e, symcons_2, tmp20671)

tmp20673 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20672)


_ = tmp20673

tmp20674 := MakeNative1(func(__e *ControlFlow, Y999 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1000 Obj) Obj {
return PrimGuard2(__e, symcn, PrimStringConcat, Y999, Y1000)
panic("unreachable")
})
panic("unreachable")
})

tmp20675 := GCons(__e, symcn, tmp20674)

tmp20676 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20675)


_ = tmp20676

tmp20677 := MakeNative1(func(__e *ControlFlow, Y1001 Obj) Obj {
return PrimGuard1(__e, symclose, PrimCloseStream, Y1001)
panic("unreachable")
})

tmp20678 := GCons(__e, symclose, tmp20677)

tmp20679 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20678)


_ = tmp20679

tmp20680 := MakeNative1(func(__e *ControlFlow, Y1002 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1003 Obj) Obj {
return TailCall2(__e, SymFn(symdeclare), Y1002, Y1003)
panic("unreachable")
})
panic("unreachable")
})

tmp20681 := GCons(__e, symdeclare, tmp20680)

tmp20682 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20681)


_ = tmp20682

tmp20683 := MakeNative1(func(__e *ControlFlow, Y1004 Obj) Obj {
return TailCall1(__e, SymFn(symdestroy), Y1004)
panic("unreachable")
})

tmp20684 := GCons(__e, symdestroy, tmp20683)

tmp20685 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20684)


_ = tmp20685

tmp20686 := MakeNative1(func(__e *ControlFlow, Y1005 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1006 Obj) Obj {
return TailCall2(__e, SymFn(symdifference), Y1005, Y1006)
panic("unreachable")
})
panic("unreachable")
})

tmp20687 := GCons(__e, symdifference, tmp20686)

tmp20688 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20687)


_ = tmp20688

tmp20689 := MakeNative1(func(__e *ControlFlow, Y1007 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1008 Obj) Obj {
_ = Y1007

return Y1008


panic("unreachable")
})
panic("unreachable")
})

tmp20690 := GCons(__e, symdo, tmp20689)

tmp20691 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20690)


_ = tmp20691

tmp20692 := MakeNative1(func(__e *ControlFlow, Y1009 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1010 Obj) Obj {
return TailCall2(__e, SymFn(symelement_2), Y1009, Y1010)
panic("unreachable")
})
panic("unreachable")
})

tmp20693 := GCons(__e, symelement_2, tmp20692)

tmp20694 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20693)


_ = tmp20694

tmp20695 := MakeNative1(func(__e *ControlFlow, Y1011 Obj) Obj {
return TailCall1(__e, SymFn(symempty_2), Y1011)
panic("unreachable")
})

tmp20696 := GCons(__e, symempty_2, tmp20695)

tmp20697 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20696)


_ = tmp20697

tmp20698 := MakeNative1(func(__e *ControlFlow, Y1012 Obj) Obj {
return TailCall1(__e, SymFn(symenable_1type_1theory), Y1012)
panic("unreachable")
})

tmp20699 := GCons(__e, symenable_1type_1theory, tmp20698)

tmp20700 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20699)


_ = tmp20700

tmp20701 := MakeNative1(func(__e *ControlFlow, Y1013 Obj) Obj {
return TailCall1(__e, SymFn(symexternal), Y1013)
panic("unreachable")
})

tmp20702 := GCons(__e, symexternal, tmp20701)

tmp20703 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20702)


_ = tmp20703

tmp20704 := MakeNative1(func(__e *ControlFlow, Y1014 Obj) Obj {
return PrimGuard1(__e, symerror_1to_1string, PrimErrorToString, Y1014)
panic("unreachable")
})

tmp20705 := GCons(__e, symerror_1to_1string, tmp20704)

tmp20706 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20705)


_ = tmp20706

tmp20707 := MakeNative1(func(__e *ControlFlow, Y1015 Obj) Obj {
return TailCall1(__e, SymFn(symeval), Y1015)
panic("unreachable")
})

tmp20708 := GCons(__e, symeval, tmp20707)

tmp20709 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20708)


_ = tmp20709

tmp20710 := MakeNative1(func(__e *ControlFlow, Y1016 Obj) Obj {
return TailCall1(__e, SymFn(symeval_1kl), Y1016)
panic("unreachable")
})

tmp20711 := GCons(__e, symeval_1kl, tmp20710)

tmp20712 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20711)


_ = tmp20712

tmp20713 := MakeNative1(func(__e *ControlFlow, Y1017 Obj) Obj {
return TailCall1(__e, SymFn(symexplode), Y1017)
panic("unreachable")
})

tmp20714 := GCons(__e, symexplode, tmp20713)

tmp20715 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20714)


_ = tmp20715

tmp20716 := MakeNative1(func(__e *ControlFlow, Y1018 Obj) Obj {
return TailCall1(__e, SymFn(symexternal), Y1018)
panic("unreachable")
})

tmp20717 := GCons(__e, symexternal, tmp20716)

tmp20718 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20717)


_ = tmp20718

tmp20719 := MakeNative1(func(__e *ControlFlow, Y1019 Obj) Obj {
return TailCall1(__e, SymFn(symfactorise), Y1019)
panic("unreachable")
})

tmp20720 := GCons(__e, symfactorise, tmp20719)

tmp20721 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20720)


_ = tmp20721

tmp20722 := MakeNative1(func(__e *ControlFlow, Y1020 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1021 Obj) Obj {
return TailCall2(__e, SymFn(symfail_1if), Y1020, Y1021)
panic("unreachable")
})
panic("unreachable")
})

tmp20723 := GCons(__e, symfail_1if, tmp20722)

tmp20724 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20723)


_ = tmp20724

tmp20725 := MakeNative1(func(__e *ControlFlow, Y1022 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1023 Obj) Obj {
return TailCall2(__e, SymFn(symfix), Y1022, Y1023)
panic("unreachable")
})
panic("unreachable")
})

tmp20726 := GCons(__e, symfix, tmp20725)

tmp20727 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20726)


_ = tmp20727

tmp20728 := MakeNative1(func(__e *ControlFlow, Y1024 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1025 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1026 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1027 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1028 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1029 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1030 Obj) Obj {
__e.TailApply(SymFn(symfindall), Y1024, Y1025, Y1026, Y1027, Y1028, Y1029, Y1030)
return nil
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20729 := GCons(__e, symfindall, tmp20728)

tmp20730 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20729)


_ = tmp20730

tmp20731 := MakeNative1(func(__e *ControlFlow, Y1031 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1032 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1033 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1034 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1035 Obj) Obj {
return TailCall5(__e, SymFn(symfork), Y1031, Y1032, Y1033, Y1034, Y1035)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20732 := GCons(__e, symfork, tmp20731)

tmp20733 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20732)


_ = tmp20733

tmp20734 := MakeNative1(func(__e *ControlFlow, Y1036 Obj) Obj {
return MakeNative0(func(__e *ControlFlow) Obj {
return Y1036
panic("unreachable")
})
panic("unreachable")
})

tmp20735 := GCons(__e, symfreeze, tmp20734)

tmp20736 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20735)


_ = tmp20736

tmp20737 := MakeNative1(func(__e *ControlFlow, Y1037 Obj) Obj {
return TailCall1(__e, SymFn(symfst), Y1037)
panic("unreachable")
})

tmp20738 := GCons(__e, symfst, tmp20737)

tmp20739 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20738)


_ = tmp20739

tmp20740 := MakeNative1(func(__e *ControlFlow, Y1038 Obj) Obj {
return TailCall1(__e, SymFn(symfn), Y1038)
panic("unreachable")
})

tmp20741 := GCons(__e, symfn, tmp20740)

tmp20742 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20741)


_ = tmp20742

tmp20743 := MakeNative1(func(__e *ControlFlow, Y1039 Obj) Obj {
return TailCall1(__e, SymFn(symfunction), Y1039)
panic("unreachable")
})

tmp20744 := GCons(__e, symfunction, tmp20743)

tmp20745 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20744)


_ = tmp20745

tmp20746 := MakeNative1(func(__e *ControlFlow, Y1040 Obj) Obj {
return TailCall1(__e, SymFn(symgensym), Y1040)
panic("unreachable")
})

tmp20747 := GCons(__e, symgensym, tmp20746)

tmp20748 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20747)


_ = tmp20748

tmp20749 := MakeNative1(func(__e *ControlFlow, Y1041 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1042 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1043 Obj) Obj {
return TailCall3(__e, SymFn(symget), Y1041, Y1042, Y1043)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20750 := GCons(__e, symget, tmp20749)

tmp20751 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20750)


_ = tmp20751

tmp20752 := MakeNative1(func(__e *ControlFlow, Y1044 Obj) Obj {
return PrimGuard1(__e, symget_1time, PrimGetTime, Y1044)
panic("unreachable")
})

tmp20753 := GCons(__e, symget_1time, tmp20752)

tmp20754 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20753)


_ = tmp20754

tmp20755 := MakeNative1(func(__e *ControlFlow, Y1045 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1046 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1047 Obj) Obj {
return GVecSet(__e, Y1045, Y1046, Y1047)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20756 := GCons(__e, symaddress_1_6, tmp20755)

tmp20757 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20756)


_ = tmp20757

tmp20758 := MakeNative1(func(__e *ControlFlow, Y1048 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1049 Obj) Obj {
return GVecGet(__e, Y1048, Y1049)
panic("unreachable")
})
panic("unreachable")
})

tmp20759 := GCons(__e, sym_5_1address, tmp20758)

tmp20760 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20759)


_ = tmp20760

tmp20761 := MakeNative1(func(__e *ControlFlow, Y1050 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1051 Obj) Obj {
return TailCall2(__e, SymFn(sym_5_1vector), Y1050, Y1051)
panic("unreachable")
})
panic("unreachable")
})

tmp20762 := GCons(__e, sym_5_1vector, tmp20761)

tmp20763 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20762)


_ = tmp20763

tmp20764 := MakeNative1(func(__e *ControlFlow, Y1052 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1053 Obj) Obj {
return GGt(__e, Y1052, Y1053)
panic("unreachable")
})
panic("unreachable")
})

tmp20765 := GCons(__e, sym_6, tmp20764)

tmp20766 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20765)


_ = tmp20766

tmp20767 := MakeNative1(func(__e *ControlFlow, Y1054 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1055 Obj) Obj {
return GGe(__e, Y1054, Y1055)
panic("unreachable")
})
panic("unreachable")
})

tmp20768 := GCons(__e, sym_6_a, tmp20767)

tmp20769 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20768)


_ = tmp20769

tmp20770 := MakeNative1(func(__e *ControlFlow, Y1056 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1057 Obj) Obj {
return GEq(__e, Y1056, Y1057)
panic("unreachable")
})
panic("unreachable")
})

tmp20771 := GCons(__e, sym_a, tmp20770)

tmp20772 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20771)


_ = tmp20772

tmp20773 := MakeNative1(func(__e *ControlFlow, Y1058 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1059 Obj) Obj {
return TailCall2(__e, SymFn(symhash), Y1058, Y1059)
panic("unreachable")
})
panic("unreachable")
})

tmp20774 := GCons(__e, symhash, tmp20773)

tmp20775 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20774)


_ = tmp20775

tmp20776 := MakeNative1(func(__e *ControlFlow, Y1060 Obj) Obj {
return GHd(__e, Y1060)
panic("unreachable")
})

tmp20777 := GCons(__e, symhd, tmp20776)

tmp20778 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20777)


_ = tmp20778

tmp20779 := MakeNative1(func(__e *ControlFlow, Y1061 Obj) Obj {
return TailCall1(__e, SymFn(symhdv), Y1061)
panic("unreachable")
})

tmp20780 := GCons(__e, symhdv, tmp20779)

tmp20781 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20780)


_ = tmp20781

tmp20782 := MakeNative1(func(__e *ControlFlow, Y1062 Obj) Obj {
return TailCall1(__e, SymFn(symhdstr), Y1062)
panic("unreachable")
})

tmp20783 := GCons(__e, symhdstr, tmp20782)

tmp20784 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20783)


_ = tmp20784

tmp20785 := MakeNative1(func(__e *ControlFlow, Y1063 Obj) Obj {
return TailCall1(__e, SymFn(symhead), Y1063)
panic("unreachable")
})

tmp20786 := GCons(__e, symhead, tmp20785)

tmp20787 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20786)


_ = tmp20787

tmp20788 := MakeNative1(func(__e *ControlFlow, Y1064 Obj) Obj {
return TailCall1(__e, SymFn(symhush), Y1064)
panic("unreachable")
})

tmp20789 := GCons(__e, symhush, tmp20788)

tmp20790 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20789)


_ = tmp20790

tmp20791 := MakeNative1(func(__e *ControlFlow, Y1065 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1066 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1067 Obj) Obj {
if True == Y1065 {
return Y1066
} else {
return Y1067
}
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20793 := GCons(__e, symif, tmp20791)

tmp20794 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20793)


_ = tmp20794

tmp20795 := MakeNative1(func(__e *ControlFlow, Y1068 Obj) Obj {
return TailCall1(__e, SymFn(syminclude), Y1068)
panic("unreachable")
})

tmp20796 := GCons(__e, syminclude, tmp20795)

tmp20797 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20796)


_ = tmp20797

tmp20798 := MakeNative1(func(__e *ControlFlow, Y1069 Obj) Obj {
return TailCall1(__e, SymFn(symin_1package), Y1069)
panic("unreachable")
})

tmp20799 := GCons(__e, symin_1package, tmp20798)

tmp20800 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20799)


_ = tmp20800

tmp20801 := MakeNative1(func(__e *ControlFlow, Y1070 Obj) Obj {
return PrimGuard1(__e, syminteger_2, PrimIsInteger, Y1070)
panic("unreachable")
})

tmp20802 := GCons(__e, syminteger_2, tmp20801)

tmp20803 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20802)


_ = tmp20803

tmp20804 := MakeNative1(func(__e *ControlFlow, Y1071 Obj) Obj {
return TailCall1(__e, SymFn(syminternal), Y1071)
panic("unreachable")
})

tmp20805 := GCons(__e, syminternal, tmp20804)

tmp20806 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20805)


_ = tmp20806

tmp20807 := MakeNative1(func(__e *ControlFlow, Y1072 Obj) Obj {
return PrimGuard1(__e, symintern, PrimIntern, Y1072)
panic("unreachable")
})

tmp20808 := GCons(__e, symintern, tmp20807)

tmp20809 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20808)


_ = tmp20809

tmp20810 := MakeNative1(func(__e *ControlFlow, Y1073 Obj) Obj {
return TailCall1(__e, SymFn(syminput), Y1073)
panic("unreachable")
})

tmp20811 := GCons(__e, syminput, tmp20810)

tmp20812 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20811)


_ = tmp20812

tmp20813 := MakeNative1(func(__e *ControlFlow, Y1074 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1075 Obj) Obj {
return TailCall2(__e, SymFn(symshen_4input_1h_7), Y1074, Y1075)
panic("unreachable")
})
panic("unreachable")
})

tmp20814 := GCons(__e, syminput_7, tmp20813)

tmp20815 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20814)


_ = tmp20815

tmp20816 := MakeNative1(func(__e *ControlFlow, Y1076 Obj) Obj {
return TailCall1(__e, SymFn(syminclude_1all_1but), Y1076)
panic("unreachable")
})

tmp20817 := GCons(__e, syminclude_1all_1but, tmp20816)

tmp20818 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20817)


_ = tmp20818

tmp20819 := MakeNative1(func(__e *ControlFlow, Y1077 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1078 Obj) Obj {
return TailCall2(__e, SymFn(symintersection), Y1077, Y1078)
panic("unreachable")
})
panic("unreachable")
})

tmp20820 := GCons(__e, symintersection, tmp20819)

tmp20821 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20820)


_ = tmp20821

tmp20822 := MakeNative1(func(__e *ControlFlow, Y1079 Obj) Obj {
return TailCall1(__e, SymFn(syminternal), Y1079)
panic("unreachable")
})

tmp20823 := GCons(__e, syminternal, tmp20822)

tmp20824 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20823)


_ = tmp20824

tmp20825 := MakeNative1(func(__e *ControlFlow, Y1080 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1081 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1082 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1083 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1084 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1085 Obj) Obj {
return TailCall6(__e, SymFn(symis), Y1080, Y1081, Y1082, Y1083, Y1084, Y1085)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20826 := GCons(__e, symis, tmp20825)

tmp20827 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20826)


_ = tmp20827

tmp20828 := MakeNative1(func(__e *ControlFlow, Y1086 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1087 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1088 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1089 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1090 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1091 Obj) Obj {
return TailCall6(__e, SymFn(symis_b), Y1086, Y1087, Y1088, Y1089, Y1090, Y1091)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20829 := GCons(__e, symis_b, tmp20828)

tmp20830 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20829)


_ = tmp20830

tmp20831 := MakeNative1(func(__e *ControlFlow, Y1092 Obj) Obj {
return TailCall1(__e, SymFn(symlength), Y1092)
panic("unreachable")
})

tmp20832 := GCons(__e, symlength, tmp20831)

tmp20833 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20832)


_ = tmp20833

tmp20834 := MakeNative1(func(__e *ControlFlow, Y1093 Obj) Obj {
return TailCall1(__e, SymFn(symlimit), Y1093)
panic("unreachable")
})

tmp20835 := GCons(__e, symlimit, tmp20834)

tmp20836 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20835)


_ = tmp20836

tmp20837 := MakeNative1(func(__e *ControlFlow, Y1094 Obj) Obj {
return TailCall1(__e, SymFn(symlineread), Y1094)
panic("unreachable")
})

tmp20838 := GCons(__e, symlineread, tmp20837)

tmp20839 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20838)


_ = tmp20839

tmp20840 := MakeNative1(func(__e *ControlFlow, Y1095 Obj) Obj {
return TailCall1(__e, SymFn(symload), Y1095)
panic("unreachable")
})

tmp20841 := GCons(__e, symload, tmp20840)

tmp20842 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20841)


_ = tmp20842

tmp20843 := MakeNative1(func(__e *ControlFlow, Y1096 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1097 Obj) Obj {
return GLt(__e, Y1096, Y1097)
panic("unreachable")
})
panic("unreachable")
})

tmp20844 := GCons(__e, sym_5, tmp20843)

tmp20845 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20844)


_ = tmp20845

tmp20846 := MakeNative1(func(__e *ControlFlow, Y1098 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1099 Obj) Obj {
return GLe(__e, Y1098, Y1099)
panic("unreachable")
})
panic("unreachable")
})

tmp20847 := GCons(__e, sym_5_a, tmp20846)

tmp20848 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20847)


_ = tmp20848

tmp20849 := MakeNative1(func(__e *ControlFlow, Y1100 Obj) Obj {
return TailCall1(__e, SymFn(symvector), Y1100)
panic("unreachable")
})

tmp20850 := GCons(__e, symvector, tmp20849)

tmp20851 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20850)


_ = tmp20851

tmp20852 := MakeNative1(func(__e *ControlFlow, Y1101 Obj) Obj {
return TailCall1(__e, SymFn(symmacroexpand), Y1101)
panic("unreachable")
})

tmp20853 := GCons(__e, symmacroexpand, tmp20852)

tmp20854 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20853)


_ = tmp20854

tmp20855 := MakeNative1(func(__e *ControlFlow, Y1102 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1103 Obj) Obj {
return TailCall2(__e, SymFn(symmap), Y1102, Y1103)
panic("unreachable")
})
panic("unreachable")
})

tmp20856 := GCons(__e, symmap, tmp20855)

tmp20857 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20856)


_ = tmp20857

tmp20858 := MakeNative1(func(__e *ControlFlow, Y1104 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1105 Obj) Obj {
return TailCall2(__e, SymFn(symmapcan), Y1104, Y1105)
panic("unreachable")
})
panic("unreachable")
})

tmp20859 := GCons(__e, symmapcan, tmp20858)

tmp20860 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20859)


_ = tmp20860

tmp20861 := MakeNative1(func(__e *ControlFlow, Y1106 Obj) Obj {
return TailCall1(__e, SymFn(symmaxinferences), Y1106)
panic("unreachable")
})

tmp20862 := GCons(__e, symmaxinferences, tmp20861)

tmp20863 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20862)


_ = tmp20863

tmp20864 := MakeNative1(func(__e *ControlFlow, Y1107 Obj) Obj {
return TailCall1(__e, SymFn(symnl), Y1107)
panic("unreachable")
})

tmp20865 := GCons(__e, symnl, tmp20864)

tmp20866 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20865)


_ = tmp20866

tmp20867 := MakeNative1(func(__e *ControlFlow, Y1108 Obj) Obj {
return GNot(__e, Y1108)
panic("unreachable")
})

tmp20868 := GCons(__e, symnot, tmp20867)

tmp20869 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20868)


_ = tmp20869

tmp20870 := MakeNative1(func(__e *ControlFlow, Y1109 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1110 Obj) Obj {
return TailCall2(__e, SymFn(symnth), Y1109, Y1110)
panic("unreachable")
})
panic("unreachable")
})

tmp20871 := GCons(__e, symnth, tmp20870)

tmp20872 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20871)


_ = tmp20872

tmp20873 := MakeNative1(func(__e *ControlFlow, Y1111 Obj) Obj {
return PrimGuard1(__e, symn_1_6string, PrimNumberToString, Y1111)
panic("unreachable")
})

tmp20874 := GCons(__e, symn_1_6string, tmp20873)

tmp20875 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20874)


_ = tmp20875

tmp20876 := MakeNative1(func(__e *ControlFlow, Y1112 Obj) Obj {
return PrimGuard1(__e, symnumber_2, PrimIsNumber, Y1112)
panic("unreachable")
})

tmp20877 := GCons(__e, symnumber_2, tmp20876)

tmp20878 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20877)


_ = tmp20878

tmp20879 := MakeNative1(func(__e *ControlFlow, Y1113 Obj) Obj {
return TailCall1(__e, SymFn(symoccurs_1check), Y1113)
panic("unreachable")
})

tmp20880 := GCons(__e, symoccurs_1check, tmp20879)

tmp20881 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20880)


_ = tmp20881

tmp20882 := MakeNative1(func(__e *ControlFlow, Y1114 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1115 Obj) Obj {
return TailCall2(__e, SymFn(symoccurrences), Y1114, Y1115)
panic("unreachable")
})
panic("unreachable")
})

tmp20883 := GCons(__e, symoccurrences, tmp20882)

tmp20884 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20883)


_ = tmp20884

tmp20885 := MakeNative1(func(__e *ControlFlow, Y1116 Obj) Obj {
return TailCall1(__e, SymFn(symoccurs_1check), Y1116)
panic("unreachable")
})

tmp20886 := GCons(__e, symoccurs_1check, tmp20885)

tmp20887 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20886)


_ = tmp20887

tmp20888 := MakeNative1(func(__e *ControlFlow, Y1117 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1118 Obj) Obj {
return PrimGuard2(__e, symopen, PrimOpenStream, Y1117, Y1118)
panic("unreachable")
})
panic("unreachable")
})

tmp20889 := GCons(__e, symopen, tmp20888)

tmp20890 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20889)


_ = tmp20890

tmp20891 := MakeNative1(func(__e *ControlFlow, Y1119 Obj) Obj {
return TailCall1(__e, SymFn(symoptimise), Y1119)
panic("unreachable")
})

tmp20892 := GCons(__e, symoptimise, tmp20891)

tmp20893 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20892)


_ = tmp20893

tmp20894 := MakeNative1(func(__e *ControlFlow, Y1120 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1121 Obj) Obj {
if True == Y1120 {
return True
} else {
return Y1121
}
panic("unreachable")
})
panic("unreachable")
})

tmp20896 := GCons(__e, symor, tmp20894)

tmp20897 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20896)


_ = tmp20897

tmp20898 := MakeNative1(func(__e *ControlFlow, Y1122 Obj) Obj {
return TailCall1(__e, SymFn(sympackage_2), Y1122)
panic("unreachable")
})

tmp20899 := GCons(__e, sympackage_2, tmp20898)

tmp20900 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20899)


_ = tmp20900

tmp20901 := MakeNative1(func(__e *ControlFlow, Y1123 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1124 Obj) Obj {
return PrimGuard2(__e, sympos, PrimPos, Y1123, Y1124)
panic("unreachable")
})
panic("unreachable")
})

tmp20902 := GCons(__e, sympos, tmp20901)

tmp20903 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20902)


_ = tmp20903

tmp20904 := MakeNative1(func(__e *ControlFlow, Y1125 Obj) Obj {
return TailCall1(__e, SymFn(sympreclude_1all_1but), Y1125)
panic("unreachable")
})

tmp20905 := GCons(__e, sympreclude_1all_1but, tmp20904)

tmp20906 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20905)


_ = tmp20906

tmp20907 := MakeNative1(func(__e *ControlFlow, Y1126 Obj) Obj {
return TailCall1(__e, SymFn(symprint), Y1126)
panic("unreachable")
})

tmp20908 := GCons(__e, symprint, tmp20907)

tmp20909 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20908)


_ = tmp20909

tmp20910 := MakeNative1(func(__e *ControlFlow, Y1127 Obj) Obj {
return TailCall1(__e, SymFn(symprofile), Y1127)
panic("unreachable")
})

tmp20911 := GCons(__e, symprofile, tmp20910)

tmp20912 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20911)


_ = tmp20912

tmp20913 := MakeNative1(func(__e *ControlFlow, Y1128 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4print_1prolog_1vector), Y1128)
panic("unreachable")
})

tmp20914 := GCons(__e, symshen_4print_1prolog_1vector, tmp20913)

tmp20915 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20914)


_ = tmp20915

tmp20916 := MakeNative1(func(__e *ControlFlow, Y1129 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4print_1freshterm), Y1129)
panic("unreachable")
})

tmp20917 := GCons(__e, symshen_4print_1freshterm, tmp20916)

tmp20918 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20917)


_ = tmp20918

tmp20919 := MakeNative1(func(__e *ControlFlow, Y1130 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4printF), Y1130)
panic("unreachable")
})

tmp20920 := GCons(__e, symshen_4printF, tmp20919)

tmp20921 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20920)


_ = tmp20921

tmp20922 := MakeNative1(func(__e *ControlFlow, Y1131 Obj) Obj {
return TailCall1(__e, SymFn(symprolog_1memory), Y1131)
panic("unreachable")
})

tmp20923 := GCons(__e, symprolog_1memory, tmp20922)

tmp20924 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20923)


_ = tmp20924

tmp20925 := MakeNative1(func(__e *ControlFlow, Y1132 Obj) Obj {
return TailCall1(__e, SymFn(symprofile_1results), Y1132)
panic("unreachable")
})

tmp20926 := GCons(__e, symprofile_1results, tmp20925)

tmp20927 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20926)


_ = tmp20927

tmp20928 := MakeNative1(func(__e *ControlFlow, Y1133 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1134 Obj) Obj {
return TailCall2(__e, SymFn(sympr), Y1133, Y1134)
panic("unreachable")
})
panic("unreachable")
})

tmp20929 := GCons(__e, sympr, tmp20928)

tmp20930 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20929)


_ = tmp20930

tmp20931 := MakeNative1(func(__e *ControlFlow, Y1135 Obj) Obj {
return TailCall1(__e, SymFn(symps), Y1135)
panic("unreachable")
})

tmp20932 := GCons(__e, symps, tmp20931)

tmp20933 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20932)


_ = tmp20933

tmp20934 := MakeNative1(func(__e *ControlFlow, Y1136 Obj) Obj {
return TailCall1(__e, SymFn(sympreclude), Y1136)
panic("unreachable")
})

tmp20935 := GCons(__e, sympreclude, tmp20934)

tmp20936 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20935)


_ = tmp20936

tmp20937 := MakeNative1(func(__e *ControlFlow, Y1137 Obj) Obj {
return TailCall1(__e, SymFn(sympreclude_1all_1but), Y1137)
panic("unreachable")
})

tmp20938 := GCons(__e, sympreclude_1all_1but, tmp20937)

tmp20939 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20938)


_ = tmp20939

tmp20940 := MakeNative1(func(__e *ControlFlow, Y1138 Obj) Obj {
return TailCall1(__e, SymFn(symprotect), Y1138)
panic("unreachable")
})

tmp20941 := GCons(__e, symprotect, tmp20940)

tmp20942 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20941)


_ = tmp20942

tmp20943 := MakeNative1(func(__e *ControlFlow, Y1139 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1140 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1141 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1142 Obj) Obj {
return TailCall4(__e, SymFn(symput), Y1139, Y1140, Y1141, Y1142)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp20944 := GCons(__e, symput, tmp20943)

tmp20945 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20944)


_ = tmp20945

tmp20946 := MakeNative1(func(__e *ControlFlow, Y1143 Obj) Obj {
return PrimGuard1(__e, symread_1file_1as_1string, PrimReadFileAsString, Y1143)
panic("unreachable")
})

tmp20947 := GCons(__e, symread_1file_1as_1string, tmp20946)

tmp20948 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20947)


_ = tmp20948

tmp20949 := MakeNative1(func(__e *ControlFlow, Y1144 Obj) Obj {
return PrimGuard1(__e, symread_1file_1as_1bytelist, PrimReadFileAsByteList, Y1144)
panic("unreachable")
})

tmp20950 := GCons(__e, symread_1file_1as_1bytelist, tmp20949)

tmp20951 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20950)


_ = tmp20951

tmp20952 := MakeNative1(func(__e *ControlFlow, Y1145 Obj) Obj {
return TailCall1(__e, SymFn(symread_1file), Y1145)
panic("unreachable")
})

tmp20953 := GCons(__e, symread_1file, tmp20952)

tmp20954 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20953)


_ = tmp20954

tmp20955 := MakeNative1(func(__e *ControlFlow, Y1146 Obj) Obj {
return TailCall1(__e, SymFn(symread), Y1146)
panic("unreachable")
})

tmp20956 := GCons(__e, symread, tmp20955)

tmp20957 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20956)


_ = tmp20957

tmp20958 := MakeNative1(func(__e *ControlFlow, Y1147 Obj) Obj {
return PrimGuard1(__e, symread_1byte, PrimReadByte, Y1147)
panic("unreachable")
})

tmp20959 := GCons(__e, symread_1byte, tmp20958)

tmp20960 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20959)


_ = tmp20960

tmp20961 := MakeNative1(func(__e *ControlFlow, Y1148 Obj) Obj {
return TailCall1(__e, SymFn(symread_1from_1string), Y1148)
panic("unreachable")
})

tmp20962 := GCons(__e, symread_1from_1string, tmp20961)

tmp20963 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20962)


_ = tmp20963

tmp20964 := MakeNative1(func(__e *ControlFlow, Y1149 Obj) Obj {
return TailCall1(__e, SymFn(symread_1from_1string_1unprocessed), Y1149)
panic("unreachable")
})

tmp20965 := GCons(__e, symread_1from_1string_1unprocessed, tmp20964)

tmp20966 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20965)


_ = tmp20966

tmp20967 := MakeNative1(func(__e *ControlFlow, Y1150 Obj) Obj {
return TailCall1(__e, SymFn(symread_1unit_1string), Y1150)
panic("unreachable")
})

tmp20968 := GCons(__e, symread_1unit_1string, tmp20967)

tmp20969 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20968)


_ = tmp20969

tmp20970 := MakeNative1(func(__e *ControlFlow, Y1151 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1152 Obj) Obj {
return TailCall2(__e, SymFn(symshen_4register_1source_1form), Y1151, Y1152)
panic("unreachable")
})
panic("unreachable")
})

tmp20971 := GCons(__e, symshen_4register_1source_1form, tmp20970)

tmp20972 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20971)


_ = tmp20972

tmp20973 := MakeNative1(func(__e *ControlFlow, Y1153 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4unregister_1source_1form), Y1153)
panic("unreachable")
})

tmp20974 := GCons(__e, symshen_4unregister_1source_1form, tmp20973)

tmp20975 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20974)


_ = tmp20975

tmp20976 := MakeNative1(func(__e *ControlFlow, Y1154 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1155 Obj) Obj {
return TailCall2(__e, SymFn(symremove), Y1154, Y1155)
panic("unreachable")
})
panic("unreachable")
})

tmp20977 := GCons(__e, symremove, tmp20976)

tmp20978 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20977)


_ = tmp20978

tmp20979 := MakeNative1(func(__e *ControlFlow, Y1156 Obj) Obj {
return TailCall1(__e, SymFn(symreverse), Y1156)
panic("unreachable")
})

tmp20980 := GCons(__e, symreverse, tmp20979)

tmp20981 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20980)


_ = tmp20981

tmp20982 := MakeNative1(func(__e *ControlFlow, Y1157 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1158 Obj) Obj {
return PrimGuard2(__e, symset, PrimSet, Y1157, Y1158)
panic("unreachable")
})
panic("unreachable")
})

tmp20983 := GCons(__e, symset, tmp20982)

tmp20984 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20983)


_ = tmp20984

tmp20985 := MakeNative1(func(__e *ControlFlow, Y1159 Obj) Obj {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, Y1159)
panic("unreachable")
})

tmp20986 := GCons(__e, symsimple_1error, tmp20985)

tmp20987 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20986)


_ = tmp20987

tmp20988 := MakeNative1(func(__e *ControlFlow, Y1160 Obj) Obj {
return TailCall1(__e, SymFn(symsnd), Y1160)
panic("unreachable")
})

tmp20989 := GCons(__e, symsnd, tmp20988)

tmp20990 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20989)


_ = tmp20990

tmp20991 := MakeNative1(func(__e *ControlFlow, Y1161 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1162 Obj) Obj {
return TailCall2(__e, SymFn(symspecialise), Y1161, Y1162)
panic("unreachable")
})
panic("unreachable")
})

tmp20992 := GCons(__e, symspecialise, tmp20991)

tmp20993 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20992)


_ = tmp20993

tmp20994 := MakeNative1(func(__e *ControlFlow, Y1163 Obj) Obj {
return TailCall1(__e, SymFn(symspy), Y1163)
panic("unreachable")
})

tmp20995 := GCons(__e, symspy, tmp20994)

tmp20996 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20995)


_ = tmp20996

tmp20997 := MakeNative1(func(__e *ControlFlow, Y1164 Obj) Obj {
return TailCall1(__e, SymFn(symstep), Y1164)
panic("unreachable")
})

tmp20998 := GCons(__e, symstep, tmp20997)

tmp20999 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp20998)


_ = tmp20999

tmp21000 := MakeNative1(func(__e *ControlFlow, Y1165 Obj) Obj {
return PrimGuard1(__e, symstr, PrimStr, Y1165)
panic("unreachable")
})

tmp21001 := GCons(__e, symstr, tmp21000)

tmp21002 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21001)


_ = tmp21002

tmp21003 := MakeNative1(func(__e *ControlFlow, Y1166 Obj) Obj {
return PrimGuard1(__e, symstring_1_6n, PrimStringToNumber, Y1166)
panic("unreachable")
})

tmp21004 := GCons(__e, symstring_1_6n, tmp21003)

tmp21005 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21004)


_ = tmp21005

tmp21006 := MakeNative1(func(__e *ControlFlow, Y1167 Obj) Obj {
return TailCall1(__e, SymFn(symstring_1_6symbol), Y1167)
panic("unreachable")
})

tmp21007 := GCons(__e, symstring_1_6symbol, tmp21006)

tmp21008 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21007)


_ = tmp21008

tmp21009 := MakeNative1(func(__e *ControlFlow, Y1168 Obj) Obj {
return PrimGuard1(__e, symstring_2, PrimIsString, Y1168)
panic("unreachable")
})

tmp21010 := GCons(__e, symstring_2, tmp21009)

tmp21011 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21010)


_ = tmp21011

tmp21012 := MakeNative1(func(__e *ControlFlow, Y1169 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1170 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1171 Obj) Obj {
return TailCall3(__e, SymFn(symsubst), Y1169, Y1170, Y1171)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp21013 := GCons(__e, symsubst, tmp21012)

tmp21014 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21013)


_ = tmp21014

tmp21015 := MakeNative1(func(__e *ControlFlow, Y1172 Obj) Obj {
return TailCall1(__e, SymFn(symsum), Y1172)
panic("unreachable")
})

tmp21016 := GCons(__e, symsum, tmp21015)

tmp21017 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21016)


_ = tmp21017

tmp21018 := MakeNative1(func(__e *ControlFlow, Y1173 Obj) Obj {
return PrimGuard1(__e, symsymbol_2, PrimIsSymbol, Y1173)
panic("unreachable")
})

tmp21019 := GCons(__e, symsymbol_2, tmp21018)

tmp21020 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21019)


_ = tmp21020

tmp21021 := MakeNative1(func(__e *ControlFlow, Y1174 Obj) Obj {
return TailCall1(__e, SymFn(symsystemf), Y1174)
panic("unreachable")
})

tmp21022 := GCons(__e, symsystemf, tmp21021)

tmp21023 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21022)


_ = tmp21023

tmp21024 := MakeNative1(func(__e *ControlFlow, Y1175 Obj) Obj {
return TailCall1(__e, SymFn(symtail), Y1175)
panic("unreachable")
})

tmp21025 := GCons(__e, symtail, tmp21024)

tmp21026 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21025)


_ = tmp21026

tmp21027 := MakeNative1(func(__e *ControlFlow, Y1176 Obj) Obj {
return GTl(__e, Y1176)
panic("unreachable")
})

tmp21028 := GCons(__e, symtl, tmp21027)

tmp21029 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21028)


_ = tmp21029

tmp21030 := MakeNative1(func(__e *ControlFlow, Y1177 Obj) Obj {
return TailCall1(__e, SymFn(symtc), Y1177)
panic("unreachable")
})

tmp21031 := GCons(__e, symtc, tmp21030)

tmp21032 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21031)


_ = tmp21032

tmp21033 := MakeNative1(func(__e *ControlFlow, Y1178 Obj) Obj {
return TailCall1(__e, SymFn(symthaw), Y1178)
panic("unreachable")
})

tmp21034 := GCons(__e, symthaw, tmp21033)

tmp21035 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21034)


_ = tmp21035

tmp21036 := MakeNative1(func(__e *ControlFlow, Y1179 Obj) Obj {
return PrimGuard1(__e, symtlstr, PrimTailString, Y1179)
panic("unreachable")
})

tmp21037 := GCons(__e, symtlstr, tmp21036)

tmp21038 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21037)


_ = tmp21038

tmp21039 := MakeNative1(func(__e *ControlFlow, Y1180 Obj) Obj {
return TailCall1(__e, SymFn(symtrack), Y1180)
panic("unreachable")
})

tmp21040 := GCons(__e, symtrack, tmp21039)

tmp21041 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21040)


_ = tmp21041

tmp21042 := MakeNative1(func(__e *ControlFlow, Y1181 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1182 Obj) Obj {
tmp21043 := MakeNative0(func(__e *ControlFlow) Obj {
return Y1181
panic("unreachable")
})

return TailCall2(__e, try_1catch, tmp21043, Y1182)


panic("unreachable")
})
panic("unreachable")
})

tmp21044 := GCons(__e, symtrap_1error, tmp21042)

tmp21045 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21044)


_ = tmp21045

tmp21046 := MakeNative1(func(__e *ControlFlow, Y1183 Obj) Obj {
return TailCall1(__e, SymFn(symtuple_2), Y1183)
panic("unreachable")
})

tmp21047 := GCons(__e, symtuple_2, tmp21046)

tmp21048 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21047)


_ = tmp21048

tmp21049 := MakeNative1(func(__e *ControlFlow, Y1184 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1185 Obj) Obj {
return Y1185
panic("unreachable")
})
panic("unreachable")
})

tmp21050 := GCons(__e, symtype, tmp21049)

tmp21051 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21050)


_ = tmp21051

tmp21052 := MakeNative1(func(__e *ControlFlow, Y1186 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1187 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1188 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1189 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1190 Obj) Obj {
return TailCall5(__e, SymFn(symreturn), Y1186, Y1187, Y1188, Y1189, Y1190)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp21053 := GCons(__e, symreturn, tmp21052)

tmp21054 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21053)


_ = tmp21054

tmp21055 := MakeNative1(func(__e *ControlFlow, Y1191 Obj) Obj {
return TailCall1(__e, SymFn(symunabsolute), Y1191)
panic("unreachable")
})

tmp21056 := GCons(__e, symunabsolute, tmp21055)

tmp21057 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21056)


_ = tmp21057

tmp21058 := MakeNative1(func(__e *ControlFlow, Y1192 Obj) Obj {
return TailCall1(__e, SymFn(symundefmacro), Y1192)
panic("unreachable")
})

tmp21059 := GCons(__e, symundefmacro, tmp21058)

tmp21060 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21059)


_ = tmp21060

tmp21061 := MakeNative1(func(__e *ControlFlow, Y1193 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1194 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1195 Obj) Obj {
return TailCall3(__e, SymFn(symunput), Y1193, Y1194, Y1195)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp21062 := GCons(__e, symunput, tmp21061)

tmp21063 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21062)


_ = tmp21063

tmp21064 := MakeNative1(func(__e *ControlFlow, Y1196 Obj) Obj {
return TailCall1(__e, SymFn(symunprofile), Y1196)
panic("unreachable")
})

tmp21065 := GCons(__e, symunprofile, tmp21064)

tmp21066 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21065)


_ = tmp21066

tmp21067 := MakeNative1(func(__e *ControlFlow, Y1197 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1198 Obj) Obj {
return TailCall2(__e, SymFn(symunion), Y1197, Y1198)
panic("unreachable")
})
panic("unreachable")
})

tmp21068 := GCons(__e, symunion, tmp21067)

tmp21069 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21068)


_ = tmp21069

tmp21070 := MakeNative1(func(__e *ControlFlow, Y1199 Obj) Obj {
return TailCall1(__e, SymFn(symuntrack), Y1199)
panic("unreachable")
})

tmp21071 := GCons(__e, symuntrack, tmp21070)

tmp21072 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21071)


_ = tmp21072

tmp21073 := MakeNative1(func(__e *ControlFlow, Y1200 Obj) Obj {
return TailCall1(__e, SymFn(symundefmacro), Y1200)
panic("unreachable")
})

tmp21074 := GCons(__e, symundefmacro, tmp21073)

tmp21075 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21074)


_ = tmp21075

tmp21076 := MakeNative1(func(__e *ControlFlow, Y1201 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1202 Obj) Obj {
return TailCall2(__e, SymFn(symupdate_1lambda_1table), Y1201, Y1202)
panic("unreachable")
})
panic("unreachable")
})

tmp21077 := GCons(__e, symupdate_1lambda_1table, tmp21076)

tmp21078 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21077)


_ = tmp21078

tmp21079 := MakeNative1(func(__e *ControlFlow, Y1203 Obj) Obj {
return TailCall1(__e, SymFn(symvector), Y1203)
panic("unreachable")
})

tmp21080 := GCons(__e, symvector, tmp21079)

tmp21081 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21080)


_ = tmp21081

tmp21082 := MakeNative1(func(__e *ControlFlow, Y1204 Obj) Obj {
return TailCall1(__e, SymFn(symvector_2), Y1204)
panic("unreachable")
})

tmp21083 := GCons(__e, symvector_2, tmp21082)

tmp21084 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21083)


_ = tmp21084

tmp21085 := MakeNative1(func(__e *ControlFlow, Y1205 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1206 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1207 Obj) Obj {
return TailCall3(__e, SymFn(symvector_1_6), Y1205, Y1206, Y1207)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp21086 := GCons(__e, symvector_1_6, tmp21085)

tmp21087 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21086)


_ = tmp21087

tmp21088 := MakeNative1(func(__e *ControlFlow, Y1208 Obj) Obj {
return GValue(__e, Y1208)
panic("unreachable")
})

tmp21089 := GCons(__e, symvalue, tmp21088)

tmp21090 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21089)


_ = tmp21090

tmp21091 := MakeNative1(func(__e *ControlFlow, Y1209 Obj) Obj {
return PrimGuard1(__e, symvariable_2, PrimIsVariable, Y1209)
panic("unreachable")
})

tmp21092 := GCons(__e, symvariable_2, tmp21091)

tmp21093 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21092)


_ = tmp21093

tmp21094 := MakeNative1(func(__e *ControlFlow, Y1210 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1211 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1212 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1213 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1214 Obj) Obj {
return TailCall5(__e, SymFn(symvar_2), Y1210, Y1211, Y1212, Y1213, Y1214)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp21095 := GCons(__e, symvar_2, tmp21094)

tmp21096 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21095)


_ = tmp21096

tmp21097 := MakeNative1(func(__e *ControlFlow, Y1215 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1216 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1217 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1218 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1219 Obj) Obj {
return TailCall5(__e, SymFn(symwhen), Y1215, Y1216, Y1217, Y1218, Y1219)
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})
panic("unreachable")
})

tmp21098 := GCons(__e, symwhen, tmp21097)

tmp21099 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21098)


_ = tmp21099

tmp21100 := MakeNative1(func(__e *ControlFlow, Y1220 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1221 Obj) Obj {
return PrimGuard2(__e, symwrite_1byte, PrimWriteByte, Y1220, Y1221)
panic("unreachable")
})
panic("unreachable")
})

tmp21101 := GCons(__e, symwrite_1byte, tmp21100)

tmp21102 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21101)


_ = tmp21102

tmp21103 := MakeNative1(func(__e *ControlFlow, Y1222 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1223 Obj) Obj {
return TailCall2(__e, SymFn(symwrite_1string), Y1222, Y1223)
panic("unreachable")
})
panic("unreachable")
})

tmp21104 := GCons(__e, symwrite_1string, tmp21103)

tmp21105 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21104)


_ = tmp21105

tmp21106 := MakeNative1(func(__e *ControlFlow, Y1224 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1225 Obj) Obj {
return TailCall2(__e, SymFn(symwrite_1to_1file), Y1224, Y1225)
panic("unreachable")
})
panic("unreachable")
})

tmp21107 := GCons(__e, symwrite_1to_1file, tmp21106)

tmp21108 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21107)


_ = tmp21108

tmp21109 := MakeNative1(func(__e *ControlFlow, Y1226 Obj) Obj {
return TailCall1(__e, SymFn(symy_1or_1n_2), Y1226)
panic("unreachable")
})

tmp21110 := GCons(__e, symy_1or_1n_2, tmp21109)

tmp21111 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21110)


_ = tmp21111

tmp21112 := MakeNative1(func(__e *ControlFlow, Y1227 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1228 Obj) Obj {
return GAdd(__e, Y1227, Y1228)
panic("unreachable")
})
panic("unreachable")
})

tmp21113 := GCons(__e, sym_7, tmp21112)

tmp21114 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21113)


_ = tmp21114

tmp21115 := MakeNative1(func(__e *ControlFlow, Y1229 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1230 Obj) Obj {
return GMul(__e, Y1229, Y1230)
panic("unreachable")
})
panic("unreachable")
})

tmp21116 := GCons(__e, sym_d, tmp21115)

tmp21117 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21116)


_ = tmp21117

tmp21118 := MakeNative1(func(__e *ControlFlow, Y1231 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1232 Obj) Obj {
return GDiv(__e, Y1231, Y1232)
panic("unreachable")
})
panic("unreachable")
})

tmp21119 := GCons(__e, sym_c, tmp21118)

tmp21120 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21119)


_ = tmp21120

tmp21121 := MakeNative1(func(__e *ControlFlow, Y1233 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1234 Obj) Obj {
return GSub(__e, Y1233, Y1234)
panic("unreachable")
})
panic("unreachable")
})

tmp21122 := GCons(__e, sym_1, tmp21121)

tmp21123 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21122)


_ = tmp21123

tmp21124 := MakeNative1(func(__e *ControlFlow, Y1235 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1236 Obj) Obj {
return TailCall2(__e, SymFn(sym_a_a), Y1235, Y1236)
panic("unreachable")
})
panic("unreachable")
})

tmp21125 := GCons(__e, sym_a_a, tmp21124)

tmp21126 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21125)


_ = tmp21126

tmp21127 := MakeNative1(func(__e *ControlFlow, Y1237 Obj) Obj {
return TailCall1(__e, SymFn(sym_5e_6), Y1237)
panic("unreachable")
})

tmp21128 := GCons(__e, sym_5e_6, tmp21127)

tmp21129 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21128)


_ = tmp21129

tmp21130 := MakeNative1(func(__e *ControlFlow, Y1238 Obj) Obj {
return TailCall1(__e, SymFn(sym_5end_6), Y1238)
panic("unreachable")
})

tmp21131 := GCons(__e, sym_5end_6, tmp21130)

tmp21132 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21131)


_ = tmp21132

tmp21133 := MakeNative1(func(__e *ControlFlow, Y1239 Obj) Obj {
return TailCall1(__e, SymFn(sym_5_b_6), Y1239)
panic("unreachable")
})

tmp21134 := GCons(__e, sym_5_b_6, tmp21133)

tmp21135 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21134)


_ = tmp21135

tmp21136 := MakeNative1(func(__e *ControlFlow, Y1240 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1241 Obj) Obj {
return TailCall2(__e, SymFn(sym_8p), Y1240, Y1241)
panic("unreachable")
})
panic("unreachable")
})

tmp21137 := GCons(__e, sym_8p, tmp21136)

tmp21138 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21137)


_ = tmp21138

tmp21139 := MakeNative1(func(__e *ControlFlow, Y1242 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1243 Obj) Obj {
return TailCall2(__e, SymFn(sym_8v), Y1242, Y1243)
panic("unreachable")
})
panic("unreachable")
})

tmp21140 := GCons(__e, sym_8v, tmp21139)

tmp21141 := Call1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21140)


_ = tmp21141

tmp21142 := MakeNative1(func(__e *ControlFlow, Y1244 Obj) Obj {
return MakeNative1(func(__e *ControlFlow, Y1245 Obj) Obj {
return TailCall2(__e, SymFn(sym_8s), Y1244, Y1245)
panic("unreachable")
})
panic("unreachable")
})

tmp21143 := GCons(__e, sym_8s, tmp21142)

return TailCall1(__e, SymFn(symshen_4set_1lambda_1form_1entry), tmp21143)


panic("unreachable")
})

tmp21144 := Call2(__e, ns2_1set, symshen_4initialise_1lambda_1forms, tmp20591)


_ = tmp21144

tmp21145 := MakeNative0(func(__e *ControlFlow) Obj {
tmp21146 := Call0(__e, SymFn(symshen_4initialise_1environment))


_ = tmp21146

tmp21147 := Call0(__e, SymFn(symshen_4initialise_1lambda_1forms))


_ = tmp21147

return TailCall0(__e, SymFn(symshen_4initialise_1signedfuncs))


panic("unreachable")
})

return TailCall2(__e, ns2_1set, symshen_4initialise, tmp21145)




panic("unreachable")
})

