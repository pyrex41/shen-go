//go:build !shen43.4

package main

import . "github.com/pyrex41/shen-go/kl"

var SequentMain = MakeNative0(func(__e *ControlFlow) Obj {
tmp11635 := MakeNative1(func(__e *ControlFlow, V3418 Obj) Obj {
tmp11650 := GConsP(__e, V3418)

var ifres11636 Obj

if True == tmp11650 {
tmp11637 := Call1(__e, SymFn(symhead), V3418)


let__11405 := tmp11637
_ = let__11405

tmp11638 := Call1(__e, SymFn(symtail), V3418)


let__11406 := tmp11638
_ = let__11406

tmp11639 := Call1(__e, SymFn(symshen_4_5datatype_1rules_6), let__11406)


let__11407 := tmp11639
_ = let__11407

tmp11648 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11407)


var ifres11640 Obj

if True == tmp11648 {
tmp11641 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11640 = tmp11641


} else {
tmp11642 := Call1(__e, SymFn(symshen_4_5_1out), let__11407)


let__11408 := tmp11642
_ = let__11408

tmp11643 := Call1(__e, SymFn(symshen_4in_1_6), let__11407)


let__11409 := tmp11643
_ = let__11409

tmp11644 := Call2(__e, SymFn(symshen_4rules_1_6prolog), let__11405, let__11408)


let__11410 := tmp11644
_ = let__11410

tmp11645 := Call1(__e, SymFn(symfn), let__11405)


tmp11646 := Call2(__e, SymFn(symshen_4remember_1datatype), let__11405, tmp11645)


tmp11647 := Call2(__e, SymFn(symshen_4comb), let__11409, tmp11646)


ifres11640 = tmp11647


}

ifres11636 = ifres11640


} else {
tmp11649 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11636 = tmp11649


}

let__11404 := ifres11636
_ = let__11404

tmp11652 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11404)


if True == tmp11652 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11404
}


panic("unreachable")
})

tmp11653 := Call2(__e, ns2_1set, symshen_4_5datatype_6, tmp11635)


_ = tmp11653

tmp11654 := MakeNative2(func(__e *ControlFlow, V3426, V3427 Obj) Obj {
tmp11655 := GValue(__e, symshen_4_ddatatypes_d)

tmp11656 := Call3(__e, SymFn(symshen_4assoc_1_6), V3426, V3427, tmp11655)


tmp11657 := PrimGuard2(__e, symset, PrimSet, symshen_4_ddatatypes_d, tmp11656)

_ = tmp11657

tmp11658 := GValue(__e, symshen_4_dalldatatypes_d)

tmp11659 := Call3(__e, SymFn(symshen_4assoc_1_6), V3426, V3427, tmp11658)


tmp11660 := PrimGuard2(__e, symset, PrimSet, symshen_4_dalldatatypes_d, tmp11659)

_ = tmp11660

return V3426


panic("unreachable")
})

tmp11661 := Call2(__e, ns2_1set, symshen_4remember_1datatype, tmp11654)


_ = tmp11661

tmp11662 := MakeNative1(func(__e *ControlFlow, V3428 Obj) Obj {
tmp11663 := Call1(__e, SymFn(symshen_4_5datatype_1rule_6), V3428)


let__11412 := tmp11663
_ = let__11412

tmp11676 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11412)


var ifres11664 Obj

if True == tmp11676 {
tmp11665 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11664 = tmp11665


} else {
tmp11666 := Call1(__e, SymFn(symshen_4_5_1out), let__11412)


let__11413 := tmp11666
_ = let__11413

tmp11667 := Call1(__e, SymFn(symshen_4in_1_6), let__11412)


let__11414 := tmp11667
_ = let__11414

tmp11668 := Call1(__e, SymFn(symshen_4_5datatype_1rules_6), let__11414)


let__11415 := tmp11668
_ = let__11415

tmp11675 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11415)


var ifres11669 Obj

if True == tmp11675 {
tmp11670 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11669 = tmp11670


} else {
tmp11671 := Call1(__e, SymFn(symshen_4_5_1out), let__11415)


let__11416 := tmp11671
_ = let__11416

tmp11672 := Call1(__e, SymFn(symshen_4in_1_6), let__11415)


let__11417 := tmp11672
_ = let__11417

tmp11673 := Call2(__e, SymFn(symappend), let__11413, let__11416)


tmp11674 := Call2(__e, SymFn(symshen_4comb), let__11417, tmp11673)


ifres11669 = tmp11674


}

ifres11664 = ifres11669


}

let__11411 := ifres11664
_ = let__11411

tmp11692 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11411)


if True == tmp11692 {
tmp11677 := Call1(__e, SymFn(sym_5_b_6), V3428)


let__11419 := tmp11677
_ = let__11419

tmp11688 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11419)


var ifres11678 Obj

if True == tmp11688 {
tmp11679 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11678 = tmp11679


} else {
tmp11680 := Call1(__e, SymFn(symshen_4_5_1out), let__11419)


let__11420 := tmp11680
_ = let__11420

tmp11681 := Call1(__e, SymFn(symshen_4in_1_6), let__11419)


let__11421 := tmp11681
_ = let__11421

tmp11686 := Call1(__e, SymFn(symempty_2), let__11420)


var ifres11682 Obj

if True == tmp11686 {
ifres11682 = Nil


} else {
tmp11683 := Call3(__e, SymFn(symshen_4app), let__11420, MakeString("\n ..."), symshen_4r)


tmp11685 := (func() Obj {
if TypedIREnabled() && HasCanonicalPrimitiveBinding(symsimple_1error) {
return PrimSimpleError(PrimGuard2(__e, symcn, PrimStringConcat, MakeString("datatype syntax error here:\n "), tmp11683))
}
__typedArg0 := PrimGuard2(__e, symcn, PrimStringConcat, MakeString("datatype syntax error here:\n "), tmp11683)
return Call1(__e, SymFn(symsimple_1error), __typedArg0)
})()

ifres11682 = tmp11685


}

tmp11687 := Call2(__e, SymFn(symshen_4comb), let__11421, ifres11682)


ifres11678 = tmp11687


}

let__11418 := ifres11678
_ = let__11418

tmp11690 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11418)


if True == tmp11690 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11418
}


} else {
return let__11411
}


panic("unreachable")
})

tmp11693 := Call2(__e, ns2_1set, symshen_4_5datatype_1rules_6, tmp11662)


_ = tmp11693

tmp11694 := MakeNative1(func(__e *ControlFlow, V3440 Obj) Obj {
tmp11695 := Call1(__e, SymFn(symshen_4_5single_6), V3440)


let__11423 := tmp11695
_ = let__11423

tmp11701 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11423)


var ifres11696 Obj

if True == tmp11701 {
tmp11697 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11696 = tmp11697


} else {
tmp11698 := Call1(__e, SymFn(symshen_4_5_1out), let__11423)


let__11424 := tmp11698
_ = let__11424

tmp11699 := Call1(__e, SymFn(symshen_4in_1_6), let__11423)


let__11425 := tmp11699
_ = let__11425

tmp11700 := Call2(__e, SymFn(symshen_4comb), let__11425, let__11424)


ifres11696 = tmp11700


}

let__11422 := ifres11696
_ = let__11422

tmp11712 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11422)


if True == tmp11712 {
tmp11702 := Call1(__e, SymFn(symshen_4_5double_6), V3440)


let__11427 := tmp11702
_ = let__11427

tmp11708 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11427)


var ifres11703 Obj

if True == tmp11708 {
tmp11704 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11703 = tmp11704


} else {
tmp11705 := Call1(__e, SymFn(symshen_4_5_1out), let__11427)


let__11428 := tmp11705
_ = let__11428

tmp11706 := Call1(__e, SymFn(symshen_4in_1_6), let__11427)


let__11429 := tmp11706
_ = let__11429

tmp11707 := Call2(__e, SymFn(symshen_4comb), let__11429, let__11428)


ifres11703 = tmp11707


}

let__11426 := ifres11703
_ = let__11426

tmp11710 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11426)


if True == tmp11710 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11426
}


} else {
return let__11422
}


panic("unreachable")
})

tmp11713 := Call2(__e, ns2_1set, symshen_4_5datatype_1rule_6, tmp11694)


_ = tmp11713

tmp11714 := MakeNative1(func(__e *ControlFlow, V3449 Obj) Obj {
tmp11715 := Call1(__e, SymFn(symshen_4_5sides_6), V3449)


let__11431 := tmp11715
_ = let__11431

tmp11747 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11431)


var ifres11716 Obj

if True == tmp11747 {
tmp11717 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11716 = tmp11717


} else {
tmp11718 := Call1(__e, SymFn(symshen_4_5_1out), let__11431)


let__11432 := tmp11718
_ = let__11432

tmp11719 := Call1(__e, SymFn(symshen_4in_1_6), let__11431)


let__11433 := tmp11719
_ = let__11433

tmp11720 := Call1(__e, SymFn(symshen_4_5prems_6), let__11433)


let__11434 := tmp11720
_ = let__11434

tmp11746 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11434)


var ifres11721 Obj

if True == tmp11746 {
tmp11722 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11721 = tmp11722


} else {
tmp11723 := Call1(__e, SymFn(symshen_4_5_1out), let__11434)


let__11435 := tmp11723
_ = let__11435

tmp11724 := Call1(__e, SymFn(symshen_4in_1_6), let__11434)


let__11436 := tmp11724
_ = let__11436

tmp11725 := Call1(__e, SymFn(symshen_4_5sng_6), let__11436)


let__11437 := tmp11725
_ = let__11437

tmp11745 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11437)


var ifres11726 Obj

if True == tmp11745 {
tmp11727 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11726 = tmp11727


} else {
tmp11728 := Call1(__e, SymFn(symshen_4in_1_6), let__11437)


let__11438 := tmp11728
_ = let__11438

tmp11729 := Call1(__e, SymFn(symshen_4_5conc_6), let__11438)


let__11439 := tmp11729
_ = let__11439

tmp11744 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11439)


var ifres11730 Obj

if True == tmp11744 {
tmp11731 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11730 = tmp11731


} else {
tmp11732 := Call1(__e, SymFn(symshen_4_5_1out), let__11439)


let__11440 := tmp11732
_ = let__11440

tmp11733 := Call1(__e, SymFn(symshen_4in_1_6), let__11439)


let__11441 := tmp11733
_ = let__11441

tmp11734 := Call1(__e, SymFn(symshen_4_5sc_6), let__11441)


let__11442 := tmp11734
_ = let__11442

tmp11743 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11442)


var ifres11735 Obj

if True == tmp11743 {
tmp11736 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11735 = tmp11736


} else {
tmp11737 := Call1(__e, SymFn(symshen_4in_1_6), let__11442)


let__11443 := tmp11737
_ = let__11443

tmp11738 := GCons(__e, let__11440, Nil)

tmp11739 := GCons(__e, let__11435, tmp11738)

tmp11740 := GCons(__e, let__11432, tmp11739)

tmp11741 := GCons(__e, tmp11740, Nil)

tmp11742 := Call2(__e, SymFn(symshen_4comb), let__11443, tmp11741)


ifres11735 = tmp11742


}

ifres11730 = ifres11735


}

ifres11726 = ifres11730


}

ifres11721 = ifres11726


}

ifres11716 = ifres11721


}

let__11430 := ifres11716
_ = let__11430

tmp11749 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11430)


if True == tmp11749 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11430
}


panic("unreachable")
})

tmp11750 := Call2(__e, ns2_1set, symshen_4_5single_6, tmp11714)


_ = tmp11750

tmp11751 := MakeNative1(func(__e *ControlFlow, V3464 Obj) Obj {
tmp11752 := Call1(__e, SymFn(symshen_4_5sides_6), V3464)


let__11445 := tmp11752
_ = let__11445

tmp11783 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11445)


var ifres11753 Obj

if True == tmp11783 {
tmp11754 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11753 = tmp11754


} else {
tmp11755 := Call1(__e, SymFn(symshen_4_5_1out), let__11445)


let__11446 := tmp11755
_ = let__11446

tmp11756 := Call1(__e, SymFn(symshen_4in_1_6), let__11445)


let__11447 := tmp11756
_ = let__11447

tmp11757 := Call1(__e, SymFn(symshen_4_5formulae_6), let__11447)


let__11448 := tmp11757
_ = let__11448

tmp11782 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11448)


var ifres11758 Obj

if True == tmp11782 {
tmp11759 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11758 = tmp11759


} else {
tmp11760 := Call1(__e, SymFn(symshen_4_5_1out), let__11448)


let__11449 := tmp11760
_ = let__11449

tmp11761 := Call1(__e, SymFn(symshen_4in_1_6), let__11448)


let__11450 := tmp11761
_ = let__11450

tmp11762 := Call1(__e, SymFn(symshen_4_5dbl_6), let__11450)


let__11451 := tmp11762
_ = let__11451

tmp11781 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11451)


var ifres11763 Obj

if True == tmp11781 {
tmp11764 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11763 = tmp11764


} else {
tmp11765 := Call1(__e, SymFn(symshen_4in_1_6), let__11451)


let__11452 := tmp11765
_ = let__11452

tmp11766 := Call1(__e, SymFn(symshen_4_5formula_6), let__11452)


let__11453 := tmp11766
_ = let__11453

tmp11780 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11453)


var ifres11767 Obj

if True == tmp11780 {
tmp11768 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11767 = tmp11768


} else {
tmp11769 := Call1(__e, SymFn(symshen_4_5_1out), let__11453)


let__11454 := tmp11769
_ = let__11454

tmp11770 := Call1(__e, SymFn(symshen_4in_1_6), let__11453)


let__11455 := tmp11770
_ = let__11455

tmp11771 := Call1(__e, SymFn(symshen_4_5sc_6), let__11455)


let__11456 := tmp11771
_ = let__11456

tmp11779 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11456)


var ifres11772 Obj

if True == tmp11779 {
tmp11773 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11772 = tmp11773


} else {
tmp11774 := Call1(__e, SymFn(symshen_4in_1_6), let__11456)


let__11457 := tmp11774
_ = let__11457

tmp11775 := GCons(__e, let__11454, Nil)

tmp11776 := GCons(__e, Nil, tmp11775)

tmp11777 := Call3(__e, SymFn(symshen_4lr_1rule), let__11446, let__11449, tmp11776)


tmp11778 := Call2(__e, SymFn(symshen_4comb), let__11457, tmp11777)


ifres11772 = tmp11778


}

ifres11767 = ifres11772


}

ifres11763 = ifres11767


}

ifres11758 = ifres11763


}

ifres11753 = ifres11758


}

let__11444 := ifres11753
_ = let__11444

tmp11785 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11444)


if True == tmp11785 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11444
}


panic("unreachable")
})

tmp11786 := Call2(__e, ns2_1set, symshen_4_5double_6, tmp11751)


_ = tmp11786

tmp11787 := MakeNative1(func(__e *ControlFlow, V3479 Obj) Obj {
tmp11788 := Call1(__e, SymFn(symshen_4_5formula_6), V3479)


let__11459 := tmp11788
_ = let__11459

tmp11808 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11459)


var ifres11789 Obj

if True == tmp11808 {
tmp11790 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11789 = tmp11790


} else {
tmp11791 := Call1(__e, SymFn(symshen_4_5_1out), let__11459)


let__11460 := tmp11791
_ = let__11460

tmp11792 := Call1(__e, SymFn(symshen_4in_1_6), let__11459)


let__11461 := tmp11792
_ = let__11461

tmp11793 := Call1(__e, SymFn(symshen_4_5sc_6), let__11461)


let__11462 := tmp11793
_ = let__11462

tmp11807 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11462)


var ifres11794 Obj

if True == tmp11807 {
tmp11795 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11794 = tmp11795


} else {
tmp11796 := Call1(__e, SymFn(symshen_4in_1_6), let__11462)


let__11463 := tmp11796
_ = let__11463

tmp11797 := Call1(__e, SymFn(symshen_4_5formulae_6), let__11463)


let__11464 := tmp11797
_ = let__11464

tmp11806 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11464)


var ifres11798 Obj

if True == tmp11806 {
tmp11799 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11798 = tmp11799


} else {
tmp11800 := Call1(__e, SymFn(symshen_4_5_1out), let__11464)


let__11465 := tmp11800
_ = let__11465

tmp11801 := Call1(__e, SymFn(symshen_4in_1_6), let__11464)


let__11466 := tmp11801
_ = let__11466

tmp11802 := GCons(__e, let__11460, Nil)

tmp11803 := GCons(__e, Nil, tmp11802)

tmp11804 := GCons(__e, tmp11803, let__11465)

tmp11805 := Call2(__e, SymFn(symshen_4comb), let__11466, tmp11804)


ifres11798 = tmp11805


}

ifres11794 = ifres11798


}

ifres11789 = ifres11794


}

let__11458 := ifres11789
_ = let__11458

tmp11827 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11458)


if True == tmp11827 {
tmp11809 := Call1(__e, SymFn(symshen_4_5formula_6), V3479)


let__11468 := tmp11809
_ = let__11468

tmp11823 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11468)


var ifres11810 Obj

if True == tmp11823 {
tmp11811 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11810 = tmp11811


} else {
tmp11812 := Call1(__e, SymFn(symshen_4_5_1out), let__11468)


let__11469 := tmp11812
_ = let__11469

tmp11813 := Call1(__e, SymFn(symshen_4in_1_6), let__11468)


let__11470 := tmp11813
_ = let__11470

tmp11814 := Call1(__e, SymFn(symshen_4_5sc_6), let__11470)


let__11471 := tmp11814
_ = let__11471

tmp11822 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11471)


var ifres11815 Obj

if True == tmp11822 {
tmp11816 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11815 = tmp11816


} else {
tmp11817 := Call1(__e, SymFn(symshen_4in_1_6), let__11471)


let__11472 := tmp11817
_ = let__11472

tmp11818 := GCons(__e, let__11469, Nil)

tmp11819 := GCons(__e, Nil, tmp11818)

tmp11820 := GCons(__e, tmp11819, Nil)

tmp11821 := Call2(__e, SymFn(symshen_4comb), let__11472, tmp11820)


ifres11815 = tmp11821


}

ifres11810 = ifres11815


}

let__11467 := ifres11810
_ = let__11467

tmp11825 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11467)


if True == tmp11825 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11467
}


} else {
return let__11458
}


panic("unreachable")
})

tmp11828 := Call2(__e, ns2_1set, symshen_4_5formulae_6, tmp11787)


_ = tmp11828

tmp11829 := MakeNative1(func(__e *ControlFlow, V3495 Obj) Obj {
tmp11830 := Call1(__e, SymFn(symshen_4_5ass_6), V3495)


let__11474 := tmp11830
_ = let__11474

tmp11848 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11474)


var ifres11831 Obj

if True == tmp11848 {
tmp11832 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11831 = tmp11832


} else {
tmp11833 := Call1(__e, SymFn(symshen_4_5_1out), let__11474)


let__11475 := tmp11833
_ = let__11475

tmp11834 := Call1(__e, SymFn(symshen_4in_1_6), let__11474)


let__11476 := tmp11834
_ = let__11476

tmp11847 := Call2(__e, SymFn(symshen_4hds_a_2), let__11476, sym_6_6)


var ifres11835 Obj

if True == tmp11847 {
tmp11836 := Call1(__e, SymFn(symtail), let__11476)


let__11477 := tmp11836
_ = let__11477

tmp11837 := Call1(__e, SymFn(symshen_4_5formula_6), let__11477)


let__11478 := tmp11837
_ = let__11478

tmp11845 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11478)


var ifres11838 Obj

if True == tmp11845 {
tmp11839 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11838 = tmp11839


} else {
tmp11840 := Call1(__e, SymFn(symshen_4_5_1out), let__11478)


let__11479 := tmp11840
_ = let__11479

tmp11841 := Call1(__e, SymFn(symshen_4in_1_6), let__11478)


let__11480 := tmp11841
_ = let__11480

tmp11842 := GCons(__e, let__11479, Nil)

tmp11843 := GCons(__e, let__11475, tmp11842)

tmp11844 := Call2(__e, SymFn(symshen_4comb), let__11480, tmp11843)


ifres11838 = tmp11844


}

ifres11835 = ifres11838


} else {
tmp11846 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11835 = tmp11846


}

ifres11831 = ifres11835


}

let__11473 := ifres11831
_ = let__11473

tmp11861 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11473)


if True == tmp11861 {
tmp11849 := Call1(__e, SymFn(symshen_4_5formula_6), V3495)


let__11482 := tmp11849
_ = let__11482

tmp11857 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11482)


var ifres11850 Obj

if True == tmp11857 {
tmp11851 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11850 = tmp11851


} else {
tmp11852 := Call1(__e, SymFn(symshen_4_5_1out), let__11482)


let__11483 := tmp11852
_ = let__11483

tmp11853 := Call1(__e, SymFn(symshen_4in_1_6), let__11482)


let__11484 := tmp11853
_ = let__11484

tmp11854 := GCons(__e, let__11483, Nil)

tmp11855 := GCons(__e, Nil, tmp11854)

tmp11856 := Call2(__e, SymFn(symshen_4comb), let__11484, tmp11855)


ifres11850 = tmp11856


}

let__11481 := ifres11850
_ = let__11481

tmp11859 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11481)


if True == tmp11859 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11481
}


} else {
return let__11473
}


panic("unreachable")
})

tmp11862 := Call2(__e, ns2_1set, symshen_4_5conc_6, tmp11829)


_ = tmp11862

tmp11863 := MakeNative1(func(__e *ControlFlow, V3508 Obj) Obj {
tmp11864 := Call1(__e, SymFn(symshen_4_5prem_6), V3508)


let__11486 := tmp11864
_ = let__11486

tmp11882 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11486)


var ifres11865 Obj

if True == tmp11882 {
tmp11866 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11865 = tmp11866


} else {
tmp11867 := Call1(__e, SymFn(symshen_4_5_1out), let__11486)


let__11487 := tmp11867
_ = let__11487

tmp11868 := Call1(__e, SymFn(symshen_4in_1_6), let__11486)


let__11488 := tmp11868
_ = let__11488

tmp11869 := Call1(__e, SymFn(symshen_4_5sc_6), let__11488)


let__11489 := tmp11869
_ = let__11489

tmp11881 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11489)


var ifres11870 Obj

if True == tmp11881 {
tmp11871 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11870 = tmp11871


} else {
tmp11872 := Call1(__e, SymFn(symshen_4in_1_6), let__11489)


let__11490 := tmp11872
_ = let__11490

tmp11873 := Call1(__e, SymFn(symshen_4_5prems_6), let__11490)


let__11491 := tmp11873
_ = let__11491

tmp11880 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11491)


var ifres11874 Obj

if True == tmp11880 {
tmp11875 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11874 = tmp11875


} else {
tmp11876 := Call1(__e, SymFn(symshen_4_5_1out), let__11491)


let__11492 := tmp11876
_ = let__11492

tmp11877 := Call1(__e, SymFn(symshen_4in_1_6), let__11491)


let__11493 := tmp11877
_ = let__11493

tmp11878 := GCons(__e, let__11487, let__11492)

tmp11879 := Call2(__e, SymFn(symshen_4comb), let__11493, tmp11878)


ifres11874 = tmp11879


}

ifres11870 = ifres11874


}

ifres11865 = ifres11870


}

let__11485 := ifres11865
_ = let__11485

tmp11892 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11485)


if True == tmp11892 {
tmp11883 := Call1(__e, SymFn(sym_5e_6), V3508)


let__11495 := tmp11883
_ = let__11495

tmp11888 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11495)


var ifres11884 Obj

if True == tmp11888 {
tmp11885 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11884 = tmp11885


} else {
tmp11886 := Call1(__e, SymFn(symshen_4in_1_6), let__11495)


let__11496 := tmp11886
_ = let__11496

tmp11887 := Call2(__e, SymFn(symshen_4comb), let__11496, Nil)


ifres11884 = tmp11887


}

let__11494 := ifres11884
_ = let__11494

tmp11890 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11494)


if True == tmp11890 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11494
}


} else {
return let__11485
}


panic("unreachable")
})

tmp11893 := Call2(__e, ns2_1set, symshen_4_5prems_6, tmp11863)


_ = tmp11893

tmp11894 := MakeNative1(func(__e *ControlFlow, V3521 Obj) Obj {
tmp11899 := Call2(__e, SymFn(symshen_4hds_a_2), V3521, sym_b)


var ifres11895 Obj

if True == tmp11899 {
tmp11896 := Call1(__e, SymFn(symtail), V3521)


let__11498 := tmp11896
_ = let__11498

tmp11897 := Call2(__e, SymFn(symshen_4comb), let__11498, sym_b)


ifres11895 = tmp11897


} else {
tmp11898 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11895 = tmp11898


}

let__11497 := ifres11895
_ = let__11497

tmp11933 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11497)


if True == tmp11933 {
tmp11900 := Call1(__e, SymFn(symshen_4_5ass_6), V3521)


let__11500 := tmp11900
_ = let__11500

tmp11918 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11500)


var ifres11901 Obj

if True == tmp11918 {
tmp11902 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11901 = tmp11902


} else {
tmp11903 := Call1(__e, SymFn(symshen_4_5_1out), let__11500)


let__11501 := tmp11903
_ = let__11501

tmp11904 := Call1(__e, SymFn(symshen_4in_1_6), let__11500)


let__11502 := tmp11904
_ = let__11502

tmp11917 := Call2(__e, SymFn(symshen_4hds_a_2), let__11502, sym_6_6)


var ifres11905 Obj

if True == tmp11917 {
tmp11906 := Call1(__e, SymFn(symtail), let__11502)


let__11503 := tmp11906
_ = let__11503

tmp11907 := Call1(__e, SymFn(symshen_4_5formula_6), let__11503)


let__11504 := tmp11907
_ = let__11504

tmp11915 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11504)


var ifres11908 Obj

if True == tmp11915 {
tmp11909 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11908 = tmp11909


} else {
tmp11910 := Call1(__e, SymFn(symshen_4_5_1out), let__11504)


let__11505 := tmp11910
_ = let__11505

tmp11911 := Call1(__e, SymFn(symshen_4in_1_6), let__11504)


let__11506 := tmp11911
_ = let__11506

tmp11912 := GCons(__e, let__11505, Nil)

tmp11913 := GCons(__e, let__11501, tmp11912)

tmp11914 := Call2(__e, SymFn(symshen_4comb), let__11506, tmp11913)


ifres11908 = tmp11914


}

ifres11905 = ifres11908


} else {
tmp11916 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11905 = tmp11916


}

ifres11901 = ifres11905


}

let__11499 := ifres11901
_ = let__11499

tmp11931 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11499)


if True == tmp11931 {
tmp11919 := Call1(__e, SymFn(symshen_4_5formula_6), V3521)


let__11508 := tmp11919
_ = let__11508

tmp11927 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11508)


var ifres11920 Obj

if True == tmp11927 {
tmp11921 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11920 = tmp11921


} else {
tmp11922 := Call1(__e, SymFn(symshen_4_5_1out), let__11508)


let__11509 := tmp11922
_ = let__11509

tmp11923 := Call1(__e, SymFn(symshen_4in_1_6), let__11508)


let__11510 := tmp11923
_ = let__11510

tmp11924 := GCons(__e, let__11509, Nil)

tmp11925 := GCons(__e, Nil, tmp11924)

tmp11926 := Call2(__e, SymFn(symshen_4comb), let__11510, tmp11925)


ifres11920 = tmp11926


}

let__11507 := ifres11920
_ = let__11507

tmp11929 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11507)


if True == tmp11929 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11507
}


} else {
return let__11499
}


} else {
return let__11497
}


panic("unreachable")
})

tmp11934 := Call2(__e, ns2_1set, symshen_4_5prem_6, tmp11894)


_ = tmp11934

tmp11935 := MakeNative1(func(__e *ControlFlow, V3536 Obj) Obj {
tmp11936 := Call1(__e, SymFn(symshen_4_5formula_6), V3536)


let__11512 := tmp11936
_ = let__11512

tmp11954 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11512)


var ifres11937 Obj

if True == tmp11954 {
tmp11938 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11937 = tmp11938


} else {
tmp11939 := Call1(__e, SymFn(symshen_4_5_1out), let__11512)


let__11513 := tmp11939
_ = let__11513

tmp11940 := Call1(__e, SymFn(symshen_4in_1_6), let__11512)


let__11514 := tmp11940
_ = let__11514

tmp11941 := Call1(__e, SymFn(symshen_4_5iscomma_6), let__11514)


let__11515 := tmp11941
_ = let__11515

tmp11953 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11515)


var ifres11942 Obj

if True == tmp11953 {
tmp11943 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11942 = tmp11943


} else {
tmp11944 := Call1(__e, SymFn(symshen_4in_1_6), let__11515)


let__11516 := tmp11944
_ = let__11516

tmp11945 := Call1(__e, SymFn(symshen_4_5ass_6), let__11516)


let__11517 := tmp11945
_ = let__11517

tmp11952 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11517)


var ifres11946 Obj

if True == tmp11952 {
tmp11947 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11946 = tmp11947


} else {
tmp11948 := Call1(__e, SymFn(symshen_4_5_1out), let__11517)


let__11518 := tmp11948
_ = let__11518

tmp11949 := Call1(__e, SymFn(symshen_4in_1_6), let__11517)


let__11519 := tmp11949
_ = let__11519

tmp11950 := GCons(__e, let__11513, let__11518)

tmp11951 := Call2(__e, SymFn(symshen_4comb), let__11519, tmp11950)


ifres11946 = tmp11951


}

ifres11942 = ifres11946


}

ifres11937 = ifres11942


}

let__11511 := ifres11937
_ = let__11511

tmp11974 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11511)


if True == tmp11974 {
tmp11955 := Call1(__e, SymFn(symshen_4_5formula_6), V3536)


let__11521 := tmp11955
_ = let__11521

tmp11962 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11521)


var ifres11956 Obj

if True == tmp11962 {
tmp11957 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11956 = tmp11957


} else {
tmp11958 := Call1(__e, SymFn(symshen_4_5_1out), let__11521)


let__11522 := tmp11958
_ = let__11522

tmp11959 := Call1(__e, SymFn(symshen_4in_1_6), let__11521)


let__11523 := tmp11959
_ = let__11523

tmp11960 := GCons(__e, let__11522, Nil)

tmp11961 := Call2(__e, SymFn(symshen_4comb), let__11523, tmp11960)


ifres11956 = tmp11961


}

let__11520 := ifres11956
_ = let__11520

tmp11972 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11520)


if True == tmp11972 {
tmp11963 := Call1(__e, SymFn(sym_5e_6), V3536)


let__11525 := tmp11963
_ = let__11525

tmp11968 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11525)


var ifres11964 Obj

if True == tmp11968 {
tmp11965 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11964 = tmp11965


} else {
tmp11966 := Call1(__e, SymFn(symshen_4in_1_6), let__11525)


let__11526 := tmp11966
_ = let__11526

tmp11967 := Call2(__e, SymFn(symshen_4comb), let__11526, Nil)


ifres11964 = tmp11967


}

let__11524 := ifres11964
_ = let__11524

tmp11970 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11524)


if True == tmp11970 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11524
}


} else {
return let__11520
}


} else {
return let__11511
}


panic("unreachable")
})

tmp11975 := Call2(__e, ns2_1set, symshen_4_5ass_6, tmp11935)


_ = tmp11975

tmp11976 := MakeNative1(func(__e *ControlFlow, V3553 Obj) Obj {
tmp11986 := GConsP(__e, V3553)

var ifres11977 Obj

if True == tmp11986 {
tmp11978 := Call1(__e, SymFn(symhead), V3553)


let__11528 := tmp11978
_ = let__11528

tmp11979 := Call1(__e, SymFn(symtail), V3553)


let__11529 := tmp11979
_ = let__11529

tmp11983 := PrimGuard1(__e, symintern, PrimIntern, MakeString(","))

tmp11984 := GEq(__e, let__11528, tmp11983)

var ifres11980 Obj

if True == tmp11984 {
tmp11981 := Call2(__e, SymFn(symshen_4comb), let__11529, symshen_4skip)


ifres11980 = tmp11981


} else {
tmp11982 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11980 = tmp11982


}

ifres11977 = ifres11980


} else {
tmp11985 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11977 = tmp11985


}

let__11527 := ifres11977
_ = let__11527

tmp11988 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11527)


if True == tmp11988 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11527
}


panic("unreachable")
})

tmp11989 := Call2(__e, ns2_1set, symshen_4_5iscomma_6, tmp11976)


_ = tmp11989

tmp11990 := MakeNative1(func(__e *ControlFlow, V3557 Obj) Obj {
tmp11991 := Call1(__e, SymFn(symshen_4_5expr_6), V3557)


let__11531 := tmp11991
_ = let__11531

tmp12014 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11531)


var ifres11992 Obj

if True == tmp12014 {
tmp11993 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11992 = tmp11993


} else {
tmp11994 := Call1(__e, SymFn(symshen_4_5_1out), let__11531)


let__11532 := tmp11994
_ = let__11532

tmp11995 := Call1(__e, SymFn(symshen_4in_1_6), let__11531)


let__11533 := tmp11995
_ = let__11533

tmp11996 := Call1(__e, SymFn(symshen_4_5iscolon_6), let__11533)


let__11534 := tmp11996
_ = let__11534

tmp12013 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11534)


var ifres11997 Obj

if True == tmp12013 {
tmp11998 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres11997 = tmp11998


} else {
tmp11999 := Call1(__e, SymFn(symshen_4in_1_6), let__11534)


let__11535 := tmp11999
_ = let__11535

tmp12000 := Call1(__e, SymFn(symshen_4_5type_6), let__11535)


let__11536 := tmp12000
_ = let__11536

tmp12012 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11536)


var ifres12001 Obj

if True == tmp12012 {
tmp12002 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12001 = tmp12002


} else {
tmp12003 := Call1(__e, SymFn(symshen_4_5_1out), let__11536)


let__11537 := tmp12003
_ = let__11537

tmp12004 := Call1(__e, SymFn(symshen_4in_1_6), let__11536)


let__11538 := tmp12004
_ = let__11538

tmp12005 := Call1(__e, SymFn(symshen_4curry), let__11532)


tmp12006 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp12007 := Call1(__e, SymFn(symshen_4rectify_1type), let__11537)


tmp12008 := GCons(__e, tmp12007, Nil)

tmp12009 := GCons(__e, tmp12006, tmp12008)

tmp12010 := GCons(__e, tmp12005, tmp12009)

tmp12011 := Call2(__e, SymFn(symshen_4comb), let__11538, tmp12010)


ifres12001 = tmp12011


}

ifres11997 = ifres12001


}

ifres11992 = ifres11997


}

let__11530 := ifres11992
_ = let__11530

tmp12025 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11530)


if True == tmp12025 {
tmp12015 := Call1(__e, SymFn(symshen_4_5expr_6), V3557)


let__11540 := tmp12015
_ = let__11540

tmp12021 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11540)


var ifres12016 Obj

if True == tmp12021 {
tmp12017 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12016 = tmp12017


} else {
tmp12018 := Call1(__e, SymFn(symshen_4_5_1out), let__11540)


let__11541 := tmp12018
_ = let__11541

tmp12019 := Call1(__e, SymFn(symshen_4in_1_6), let__11540)


let__11542 := tmp12019
_ = let__11542

tmp12020 := Call2(__e, SymFn(symshen_4comb), let__11542, let__11541)


ifres12016 = tmp12020


}

let__11539 := ifres12016
_ = let__11539

tmp12023 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11539)


if True == tmp12023 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11539
}


} else {
return let__11530
}


panic("unreachable")
})

tmp12026 := Call2(__e, ns2_1set, symshen_4_5formula_6, tmp11990)


_ = tmp12026

tmp12027 := MakeNative1(func(__e *ControlFlow, V3571 Obj) Obj {
tmp12037 := GConsP(__e, V3571)

var ifres12028 Obj

if True == tmp12037 {
tmp12029 := Call1(__e, SymFn(symhead), V3571)


let__11544 := tmp12029
_ = let__11544

tmp12030 := Call1(__e, SymFn(symtail), V3571)


let__11545 := tmp12030
_ = let__11545

tmp12034 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp12035 := GEq(__e, let__11544, tmp12034)

var ifres12031 Obj

if True == tmp12035 {
tmp12032 := Call2(__e, SymFn(symshen_4comb), let__11545, symshen_4skip)


ifres12031 = tmp12032


} else {
tmp12033 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12031 = tmp12033


}

ifres12028 = ifres12031


} else {
tmp12036 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12028 = tmp12036


}

let__11543 := ifres12028
_ = let__11543

tmp12039 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11543)


if True == tmp12039 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11543
}


panic("unreachable")
})

tmp12040 := Call2(__e, ns2_1set, symshen_4_5iscolon_6, tmp12027)


_ = tmp12040

tmp12041 := MakeNative1(func(__e *ControlFlow, V3575 Obj) Obj {
tmp12042 := Call1(__e, SymFn(symshen_4_5side_6), V3575)


let__11547 := tmp12042
_ = let__11547

tmp12055 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11547)


var ifres12043 Obj

if True == tmp12055 {
tmp12044 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12043 = tmp12044


} else {
tmp12045 := Call1(__e, SymFn(symshen_4_5_1out), let__11547)


let__11548 := tmp12045
_ = let__11548

tmp12046 := Call1(__e, SymFn(symshen_4in_1_6), let__11547)


let__11549 := tmp12046
_ = let__11549

tmp12047 := Call1(__e, SymFn(symshen_4_5sides_6), let__11549)


let__11550 := tmp12047
_ = let__11550

tmp12054 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11550)


var ifres12048 Obj

if True == tmp12054 {
tmp12049 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12048 = tmp12049


} else {
tmp12050 := Call1(__e, SymFn(symshen_4_5_1out), let__11550)


let__11551 := tmp12050
_ = let__11551

tmp12051 := Call1(__e, SymFn(symshen_4in_1_6), let__11550)


let__11552 := tmp12051
_ = let__11552

tmp12052 := GCons(__e, let__11548, let__11551)

tmp12053 := Call2(__e, SymFn(symshen_4comb), let__11552, tmp12052)


ifres12048 = tmp12053


}

ifres12043 = ifres12048


}

let__11546 := ifres12043
_ = let__11546

tmp12065 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11546)


if True == tmp12065 {
tmp12056 := Call1(__e, SymFn(sym_5e_6), V3575)


let__11554 := tmp12056
_ = let__11554

tmp12061 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11554)


var ifres12057 Obj

if True == tmp12061 {
tmp12058 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12057 = tmp12058


} else {
tmp12059 := Call1(__e, SymFn(symshen_4in_1_6), let__11554)


let__11555 := tmp12059
_ = let__11555

tmp12060 := Call2(__e, SymFn(symshen_4comb), let__11555, Nil)


ifres12057 = tmp12060


}

let__11553 := ifres12057
_ = let__11553

tmp12063 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11553)


if True == tmp12063 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11553
}


} else {
return let__11546
}


panic("unreachable")
})

tmp12066 := Call2(__e, ns2_1set, symshen_4_5sides_6, tmp12041)


_ = tmp12066

tmp12067 := MakeNative1(func(__e *ControlFlow, V3586 Obj) Obj {
tmp12079 := Call2(__e, SymFn(symshen_4hds_a_2), V3586, symif)


var ifres12068 Obj

if True == tmp12079 {
tmp12069 := Call1(__e, SymFn(symtail), V3586)


let__11557 := tmp12069
_ = let__11557

tmp12077 := GConsP(__e, let__11557)

var ifres12070 Obj

if True == tmp12077 {
tmp12071 := Call1(__e, SymFn(symhead), let__11557)


let__11558 := tmp12071
_ = let__11558

tmp12072 := Call1(__e, SymFn(symtail), let__11557)


let__11559 := tmp12072
_ = let__11559

tmp12073 := GCons(__e, let__11558, Nil)

tmp12074 := GCons(__e, symif, tmp12073)

tmp12075 := Call2(__e, SymFn(symshen_4comb), let__11559, tmp12074)


ifres12070 = tmp12075


} else {
tmp12076 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12070 = tmp12076


}

ifres12068 = ifres12070


} else {
tmp12078 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12068 = tmp12078


}

let__11556 := ifres12068
_ = let__11556

tmp12135 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11556)


if True == tmp12135 {
tmp12097 := Call2(__e, SymFn(symshen_4hds_a_2), V3586, symlet)


var ifres12080 Obj

if True == tmp12097 {
tmp12081 := Call1(__e, SymFn(symtail), V3586)


let__11561 := tmp12081
_ = let__11561

tmp12095 := GConsP(__e, let__11561)

var ifres12082 Obj

if True == tmp12095 {
tmp12083 := Call1(__e, SymFn(symhead), let__11561)


let__11562 := tmp12083
_ = let__11562

tmp12084 := Call1(__e, SymFn(symtail), let__11561)


let__11563 := tmp12084
_ = let__11563

tmp12093 := GConsP(__e, let__11563)

var ifres12085 Obj

if True == tmp12093 {
tmp12086 := Call1(__e, SymFn(symhead), let__11563)


let__11564 := tmp12086
_ = let__11564

tmp12087 := Call1(__e, SymFn(symtail), let__11563)


let__11565 := tmp12087
_ = let__11565

tmp12088 := GCons(__e, let__11564, Nil)

tmp12089 := GCons(__e, let__11562, tmp12088)

tmp12090 := GCons(__e, symlet, tmp12089)

tmp12091 := Call2(__e, SymFn(symshen_4comb), let__11565, tmp12090)


ifres12085 = tmp12091


} else {
tmp12092 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12085 = tmp12092


}

ifres12082 = ifres12085


} else {
tmp12094 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12082 = tmp12094


}

ifres12080 = ifres12082


} else {
tmp12096 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12080 = tmp12096


}

let__11560 := ifres12080
_ = let__11560

tmp12133 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11560)


if True == tmp12133 {
tmp12112 := Call2(__e, SymFn(symshen_4hds_a_2), V3586, symctxt)


var ifres12098 Obj

if True == tmp12112 {
tmp12099 := Call1(__e, SymFn(symtail), V3586)


let__11567 := tmp12099
_ = let__11567

tmp12110 := GConsP(__e, let__11567)

var ifres12100 Obj

if True == tmp12110 {
tmp12101 := Call1(__e, SymFn(symhead), let__11567)


let__11568 := tmp12101
_ = let__11568

tmp12102 := Call1(__e, SymFn(symtail), let__11567)


let__11569 := tmp12102
_ = let__11569

tmp12108 := PrimGuard1(__e, symvariable_2, PrimIsVariable, let__11568)

var ifres12103 Obj

if True == tmp12108 {
tmp12104 := GCons(__e, let__11568, Nil)

tmp12105 := GCons(__e, symctxt, tmp12104)

tmp12106 := Call2(__e, SymFn(symshen_4comb), let__11569, tmp12105)


ifres12103 = tmp12106


} else {
tmp12107 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12103 = tmp12107


}

ifres12100 = ifres12103


} else {
tmp12109 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12100 = tmp12109


}

ifres12098 = ifres12100


} else {
tmp12111 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12098 = tmp12111


}

let__11566 := ifres12098
_ = let__11566

tmp12131 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11566)


if True == tmp12131 {
tmp12127 := Call2(__e, SymFn(symshen_4hds_a_2), V3586, symsqts)


var ifres12113 Obj

if True == tmp12127 {
tmp12114 := Call1(__e, SymFn(symtail), V3586)


let__11571 := tmp12114
_ = let__11571

tmp12125 := GConsP(__e, let__11571)

var ifres12115 Obj

if True == tmp12125 {
tmp12116 := Call1(__e, SymFn(symhead), let__11571)


let__11572 := tmp12116
_ = let__11572

tmp12117 := Call1(__e, SymFn(symtail), let__11571)


let__11573 := tmp12117
_ = let__11573

tmp12123 := PrimGuard1(__e, symvariable_2, PrimIsVariable, let__11572)

var ifres12118 Obj

if True == tmp12123 {
tmp12119 := GCons(__e, let__11572, Nil)

tmp12120 := GCons(__e, symsqts, tmp12119)

tmp12121 := Call2(__e, SymFn(symshen_4comb), let__11573, tmp12120)


ifres12118 = tmp12121


} else {
tmp12122 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12118 = tmp12122


}

ifres12115 = ifres12118


} else {
tmp12124 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12115 = tmp12124


}

ifres12113 = ifres12115


} else {
tmp12126 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12113 = tmp12126


}

let__11570 := ifres12113
_ = let__11570

tmp12129 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11570)


if True == tmp12129 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11570
}


} else {
return let__11566
}


} else {
return let__11560
}


} else {
return let__11556
}


panic("unreachable")
})

tmp12136 := Call2(__e, ns2_1set, symshen_4_5side_6, tmp12067)


_ = tmp12136

tmp12137 := MakeNative3(func(__e *ControlFlow, V3611, V3612, V3613 Obj) Obj {
tmp12164 := GConsP(__e, V3613)

var ifres12154 Obj

if True == tmp12164 {
tmp12162 := GHd(__e, V3613)

tmp12163 := GEq(__e, Nil, tmp12162)

var ifres12155 Obj

if True == tmp12163 {
tmp12160 := GTl(__e, V3613)

tmp12161 := GConsP(__e, tmp12160)

var ifres12156 Obj

if True == tmp12161 {
tmp12157 := GTl(__e, V3613)

tmp12158 := GTl(__e, tmp12157)

tmp12159 := GEq(__e, Nil, tmp12158)

ifres12156 = tmp12159


} else {
ifres12156 = False


}

ifres12155 = ifres12156


} else {
ifres12155 = False


}

ifres12154 = ifres12155


} else {
ifres12154 = False


}

if True == ifres12154 {
tmp12138 := Call1(__e, SymFn(symgensym), symP)


let__11574 := tmp12138
_ = let__11574

tmp12139 := GTl(__e, V3613)

tmp12140 := GCons(__e, let__11574, Nil)

tmp12141 := GCons(__e, tmp12139, tmp12140)

let__11575 := tmp12141
_ = let__11575

tmp12142 := Call1(__e, SymFn(symshen_4coll_1formulae), V3612)


tmp12143 := GCons(__e, let__11574, Nil)

tmp12144 := GCons(__e, tmp12142, tmp12143)

let__11576 := tmp12144
_ = let__11576

tmp12145 := GCons(__e, let__11576, Nil)

tmp12146 := GCons(__e, let__11575, Nil)

tmp12147 := GCons(__e, tmp12145, tmp12146)

tmp12148 := GCons(__e, V3611, tmp12147)

let__11577 := tmp12148
_ = let__11577

tmp12149 := GCons(__e, V3613, Nil)

tmp12150 := GCons(__e, V3612, tmp12149)

tmp12151 := GCons(__e, V3611, tmp12150)

let__11578 := tmp12151
_ = let__11578

tmp12152 := GCons(__e, let__11577, Nil)

return GCons(__e, let__11578, tmp12152)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.lr-rule"))
}


panic("unreachable")
})

tmp12165 := Call2(__e, ns2_1set, symshen_4lr_1rule, tmp12137)


_ = tmp12165

tmp12166 := MakeNative1(func(__e *ControlFlow, V3621 Obj) Obj {
tmp12191 := GEq(__e, Nil, V3621)

if True == tmp12191 {
return Nil
} else {
tmp12189 := GConsP(__e, V3621)

var ifres12173 Obj

if True == tmp12189 {
tmp12187 := GHd(__e, V3621)

tmp12188 := GConsP(__e, tmp12187)

var ifres12174 Obj

if True == tmp12188 {
tmp12184 := GHd(__e, V3621)

tmp12185 := GHd(__e, tmp12184)

tmp12186 := GEq(__e, Nil, tmp12185)

var ifres12175 Obj

if True == tmp12186 {
tmp12181 := GHd(__e, V3621)

tmp12182 := GTl(__e, tmp12181)

tmp12183 := GConsP(__e, tmp12182)

var ifres12176 Obj

if True == tmp12183 {
tmp12177 := GHd(__e, V3621)

tmp12178 := GTl(__e, tmp12177)

tmp12179 := GTl(__e, tmp12178)

tmp12180 := GEq(__e, Nil, tmp12179)

ifres12176 = tmp12180


} else {
ifres12176 = False


}

ifres12175 = ifres12176


} else {
ifres12175 = False


}

ifres12174 = ifres12175


} else {
ifres12174 = False


}

ifres12173 = ifres12174


} else {
ifres12173 = False


}

if True == ifres12173 {
tmp12167 := GHd(__e, V3621)

tmp12168 := GTl(__e, tmp12167)

tmp12169 := GHd(__e, tmp12168)

tmp12170 := GTl(__e, V3621)

tmp12171 := Call1(__e, SymFn(symshen_4coll_1formulae), tmp12170)


return GCons(__e, tmp12169, tmp12171)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.coll-formulae"))
}


}


panic("unreachable")
})

tmp12192 := Call2(__e, ns2_1set, symshen_4coll_1formulae, tmp12166)


_ = tmp12192

tmp12193 := MakeNative1(func(__e *ControlFlow, V3622 Obj) Obj {
tmp12204 := GConsP(__e, V3622)

var ifres12194 Obj

if True == tmp12204 {
tmp12195 := Call1(__e, SymFn(symhead), V3622)


let__11580 := tmp12195
_ = let__11580

tmp12196 := Call1(__e, SymFn(symtail), V3622)


let__11581 := tmp12196
_ = let__11581

tmp12201 := Call1(__e, SymFn(symshen_4key_1in_1sequent_1calculus_2), let__11580)


tmp12202 := GNot(__e, tmp12201)

var ifres12197 Obj

if True == tmp12202 {
tmp12198 := Call1(__e, SymFn(symmacroexpand), let__11580)


tmp12199 := Call2(__e, SymFn(symshen_4comb), let__11581, tmp12198)


ifres12197 = tmp12199


} else {
tmp12200 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12197 = tmp12200


}

ifres12194 = ifres12197


} else {
tmp12203 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12194 = tmp12203


}

let__11579 := ifres12194
_ = let__11579

tmp12206 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11579)


if True == tmp12206 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11579
}


panic("unreachable")
})

tmp12207 := Call2(__e, ns2_1set, symshen_4_5expr_6, tmp12193)


_ = tmp12207

tmp12208 := MakeNative1(func(__e *ControlFlow, V3626 Obj) Obj {
tmp12212 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

tmp12213 := PrimGuard1(__e, symintern, PrimIntern, MakeString(","))

tmp12214 := PrimGuard1(__e, symintern, PrimIntern, MakeString(":"))

tmp12215 := GCons(__e, sym_5_1_1, Nil)

tmp12216 := GCons(__e, tmp12214, tmp12215)

tmp12217 := GCons(__e, tmp12213, tmp12216)

tmp12218 := GCons(__e, tmp12212, tmp12217)

tmp12219 := GCons(__e, sym_6_6, tmp12218)

tmp12220 := Call2(__e, SymFn(symelement_2), V3626, tmp12219)


if True == tmp12220 {
return True
} else {
tmp12210 := Call1(__e, SymFn(symshen_4sng_2), V3626)


if True == tmp12210 {
return True
} else {
return TailCall1(__e, SymFn(symshen_4dbl_2), V3626)
}


}


panic("unreachable")
})

tmp12221 := Call2(__e, ns2_1set, symshen_4key_1in_1sequent_1calculus_2, tmp12208)


_ = tmp12221

tmp12222 := MakeNative1(func(__e *ControlFlow, V3627 Obj) Obj {
tmp12223 := Call1(__e, SymFn(symshen_4_5expr_6), V3627)


let__11583 := tmp12223
_ = let__11583

tmp12229 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11583)


var ifres12224 Obj

if True == tmp12229 {
tmp12225 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12224 = tmp12225


} else {
tmp12226 := Call1(__e, SymFn(symshen_4_5_1out), let__11583)


let__11584 := tmp12226
_ = let__11584

tmp12227 := Call1(__e, SymFn(symshen_4in_1_6), let__11583)


let__11585 := tmp12227
_ = let__11585

tmp12228 := Call2(__e, SymFn(symshen_4comb), let__11585, let__11584)


ifres12224 = tmp12228


}

let__11582 := ifres12224
_ = let__11582

tmp12231 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11582)


if True == tmp12231 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11582
}


panic("unreachable")
})

tmp12232 := Call2(__e, ns2_1set, symshen_4_5type_6, tmp12222)


_ = tmp12232

tmp12233 := MakeNative1(func(__e *ControlFlow, V3632 Obj) Obj {
tmp12242 := GConsP(__e, V3632)

var ifres12234 Obj

if True == tmp12242 {
tmp12235 := Call1(__e, SymFn(symhead), V3632)


let__11587 := tmp12235
_ = let__11587

tmp12236 := Call1(__e, SymFn(symtail), V3632)


let__11588 := tmp12236
_ = let__11588

tmp12240 := Call1(__e, SymFn(symshen_4dbl_2), let__11587)


var ifres12237 Obj

if True == tmp12240 {
tmp12238 := Call2(__e, SymFn(symshen_4comb), let__11588, let__11587)


ifres12237 = tmp12238


} else {
tmp12239 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12237 = tmp12239


}

ifres12234 = ifres12237


} else {
tmp12241 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12234 = tmp12241


}

let__11586 := ifres12234
_ = let__11586

tmp12244 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11586)


if True == tmp12244 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11586
}


panic("unreachable")
})

tmp12245 := Call2(__e, ns2_1set, symshen_4_5dbl_6, tmp12233)


_ = tmp12245

tmp12246 := MakeNative1(func(__e *ControlFlow, V3636 Obj) Obj {
tmp12255 := GConsP(__e, V3636)

var ifres12247 Obj

if True == tmp12255 {
tmp12248 := Call1(__e, SymFn(symhead), V3636)


let__11590 := tmp12248
_ = let__11590

tmp12249 := Call1(__e, SymFn(symtail), V3636)


let__11591 := tmp12249
_ = let__11591

tmp12253 := Call1(__e, SymFn(symshen_4sng_2), let__11590)


var ifres12250 Obj

if True == tmp12253 {
tmp12251 := Call2(__e, SymFn(symshen_4comb), let__11591, let__11590)


ifres12250 = tmp12251


} else {
tmp12252 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12250 = tmp12252


}

ifres12247 = ifres12250


} else {
tmp12254 := Call0(__e, SymFn(symshen_4parse_1failure))


ifres12247 = tmp12254


}

let__11589 := ifres12247
_ = let__11589

tmp12257 := Call1(__e, SymFn(symshen_4parse_1failure_2), let__11589)


if True == tmp12257 {
return TailCall0(__e, SymFn(symshen_4parse_1failure))
} else {
return let__11589
}


panic("unreachable")
})

tmp12258 := Call2(__e, ns2_1set, symshen_4_5sng_6, tmp12246)


_ = tmp12258

tmp12259 := MakeNative1(func(__e *ControlFlow, V3640 Obj) Obj {
tmp12262 := PrimGuard1(__e, symsymbol_2, PrimIsSymbol, V3640)

if True == tmp12262 {
tmp12260 := PrimGuard1(__e, symstr, PrimStr, V3640)

return TailCall1(__e, SymFn(symshen_4sng_1h_2), tmp12260)


} else {
return False
}


panic("unreachable")
})

tmp12263 := Call2(__e, ns2_1set, symshen_4sng_2, tmp12259)


_ = tmp12263

tmp12264 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V3643 := __self1
_ = V3643
tmp12272 := GEq(__e, MakeString("___"), V3643)

if True == tmp12272 {
return True
} else {
tmp12270 := Call1(__e, SymFn(symshen_4_7string_2), V3643)


var ifres12267 Obj

if True == tmp12270 {
tmp12268 := Call1(__e, SymFn(symhdstr), V3643)


tmp12269 := GEq(__e, MakeString("_"), tmp12268)

ifres12267 = tmp12269


} else {
ifres12267 = False


}

if True == ifres12267 {
if SymFn(symshen_4sng_1h_2) == __self {
__self1 = PrimGuard1(__e, symtlstr, PrimTailString, V3643)
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4sng_1h_2), PrimGuard1(__e, symtlstr, PrimTailString, V3643))


} else {
return False
}


}


panic("unreachable")
})
return __self
})()

tmp12273 := Call2(__e, ns2_1set, symshen_4sng_1h_2, tmp12264)


_ = tmp12273

tmp12274 := MakeNative1(func(__e *ControlFlow, V3644 Obj) Obj {
tmp12277 := PrimGuard1(__e, symsymbol_2, PrimIsSymbol, V3644)

if True == tmp12277 {
tmp12275 := PrimGuard1(__e, symstr, PrimStr, V3644)

return TailCall1(__e, SymFn(symshen_4dbl_1h_2), tmp12275)


} else {
return False
}


panic("unreachable")
})

tmp12278 := Call2(__e, ns2_1set, symshen_4dbl_2, tmp12274)


_ = tmp12278

tmp12279 := (func() Obj {
var __self Obj
__self = MakeNative1(func(__e *ControlFlow, __self1 Obj) Obj {
__selftop:
V3647 := __self1
_ = V3647
tmp12287 := GEq(__e, MakeString("==="), V3647)

if True == tmp12287 {
return True
} else {
tmp12285 := Call1(__e, SymFn(symshen_4_7string_2), V3647)


var ifres12282 Obj

if True == tmp12285 {
tmp12283 := Call1(__e, SymFn(symhdstr), V3647)


tmp12284 := GEq(__e, MakeString("="), tmp12283)

ifres12282 = tmp12284


} else {
ifres12282 = False


}

if True == ifres12282 {
if SymFn(symshen_4dbl_1h_2) == __self {
__self1 = PrimGuard1(__e, symtlstr, PrimTailString, V3647)
__e.Tick()
goto __selftop
}
return TailCall1(__e, SymFn(symshen_4dbl_1h_2), PrimGuard1(__e, symtlstr, PrimTailString, V3647))


} else {
return False
}


}


panic("unreachable")
})
return __self
})()

tmp12288 := Call2(__e, ns2_1set, symshen_4dbl_1h_2, tmp12279)


_ = tmp12288

tmp12289 := MakeNative2(func(__e *ControlFlow, V3648, V3649 Obj) Obj {
tmp12290 := MakeNative1(func(__e *ControlFlow, Z3651 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4rule_1_6clause), Z3651)
panic("unreachable")
})

tmp12291 := Call2(__e, SymFn(symmapcan), tmp12290, V3649)


let__11592 := tmp12291
_ = let__11592

tmp12292 := GCons(__e, V3648, let__11592)

tmp12293 := GCons(__e, symdefprolog, tmp12292)

let__11593 := tmp12293
_ = let__11593

return TailCall1(__e, SymFn(symeval), let__11593)


panic("unreachable")
})

tmp12294 := Call2(__e, ns2_1set, symshen_4rules_1_6prolog, tmp12289)


_ = tmp12294

tmp12295 := MakeNative1(func(__e *ControlFlow, V3653 Obj) Obj {
tmp12349 := GConsP(__e, V3653)

var ifres12319 Obj

if True == tmp12349 {
tmp12347 := GTl(__e, V3653)

tmp12348 := GConsP(__e, tmp12347)

var ifres12320 Obj

if True == tmp12348 {
tmp12344 := GTl(__e, V3653)

tmp12345 := GTl(__e, tmp12344)

tmp12346 := GConsP(__e, tmp12345)

var ifres12321 Obj

if True == tmp12346 {
tmp12340 := GTl(__e, V3653)

tmp12341 := GTl(__e, tmp12340)

tmp12342 := GHd(__e, tmp12341)

tmp12343 := GConsP(__e, tmp12342)

var ifres12322 Obj

if True == tmp12343 {
tmp12335 := GTl(__e, V3653)

tmp12336 := GTl(__e, tmp12335)

tmp12337 := GHd(__e, tmp12336)

tmp12338 := GTl(__e, tmp12337)

tmp12339 := GConsP(__e, tmp12338)

var ifres12323 Obj

if True == tmp12339 {
tmp12329 := GTl(__e, V3653)

tmp12330 := GTl(__e, tmp12329)

tmp12331 := GHd(__e, tmp12330)

tmp12332 := GTl(__e, tmp12331)

tmp12333 := GTl(__e, tmp12332)

tmp12334 := GEq(__e, Nil, tmp12333)

var ifres12324 Obj

if True == tmp12334 {
tmp12325 := GTl(__e, V3653)

tmp12326 := GTl(__e, tmp12325)

tmp12327 := GTl(__e, tmp12326)

tmp12328 := GEq(__e, Nil, tmp12327)

ifres12324 = tmp12328


} else {
ifres12324 = False


}

ifres12323 = ifres12324


} else {
ifres12323 = False


}

ifres12322 = ifres12323


} else {
ifres12322 = False


}

ifres12321 = ifres12322


} else {
ifres12321 = False


}

ifres12320 = ifres12321


} else {
ifres12320 = False


}

ifres12319 = ifres12320


} else {
ifres12319 = False


}

if True == ifres12319 {
tmp12296 := GTl(__e, V3653)

tmp12297 := GTl(__e, tmp12296)

tmp12298 := GHd(__e, tmp12297)

tmp12299 := GTl(__e, tmp12298)

tmp12300 := GHd(__e, tmp12299)

tmp12301 := Call1(__e, SymFn(symshen_4extract_1vars), tmp12300)


let__11594 := tmp12301
_ = let__11594

tmp12302 := GTl(__e, V3653)

tmp12303 := GTl(__e, tmp12302)

tmp12304 := GHd(__e, tmp12303)

tmp12305 := GTl(__e, tmp12304)

tmp12306 := GHd(__e, tmp12305)

tmp12307 := Call1(__e, SymFn(symshen_4rule_1_6head), tmp12306)


tmp12308 := GCons(__e, sym_5_1_1, Nil)

tmp12309 := GHd(__e, V3653)

tmp12310 := GTl(__e, V3653)

tmp12311 := GHd(__e, tmp12310)

tmp12312 := GTl(__e, V3653)

tmp12313 := GTl(__e, tmp12312)

tmp12314 := GHd(__e, tmp12313)

tmp12315 := GHd(__e, tmp12314)

tmp12316 := Call5(__e, SymFn(symshen_4rule_1_6body), let__11594, symAssumptions, tmp12309, tmp12311, tmp12315)


tmp12317 := Call2(__e, SymFn(symappend), tmp12308, tmp12316)


return TailCall2(__e, SymFn(symappend), tmp12307, tmp12317)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4rule_1_6clause)
}


panic("unreachable")
})

tmp12350 := Call2(__e, ns2_1set, symshen_4rule_1_6clause, tmp12295)


_ = tmp12350

tmp12351 := MakeNative1(func(__e *ControlFlow, V3655 Obj) Obj {
tmp12352 := Call1(__e, SymFn(symshen_4macro_1_8ch), V3655)


tmp12353 := GCons(__e, symAssumptions, Nil)

return GCons(__e, tmp12352, tmp12353)


panic("unreachable")
})

tmp12354 := Call2(__e, ns2_1set, symshen_4rule_1_6head, tmp12351)


_ = tmp12354

tmp12355 := MakeNative1(func(__e *ControlFlow, V3656 Obj) Obj {
tmp12356 := GCons(__e, V3656, Nil)

return GCons(__e, symshen_4_8ch, tmp12356)


panic("unreachable")
})

tmp12357 := Call2(__e, ns2_1set, symshen_4macro_1_8ch, tmp12355)


_ = tmp12357

tmp12358 := MakeNative1(func(__e *ControlFlow, V3657 Obj) Obj {
tmp12359 := GCons(__e, V3657, Nil)

return GCons(__e, symshen_4_8c, tmp12359)


panic("unreachable")
})

tmp12360 := Call2(__e, ns2_1set, symshen_4macro_1_8c, tmp12358)


_ = tmp12360

tmp12361 := MakeNative5(func(__e *ControlFlow, V3658, V3659, V3660, V3661, V3662 Obj) Obj {
tmp12389 := GEq(__e, Nil, V3662)

if True == tmp12389 {
return TailCall5(__e, SymFn(symshen_4side_1conditions_1_6goals), Nil, V3658, V3659, V3660, V3661)
} else {
tmp12387 := GEq(__e, Nil, V3661)

var ifres12382 Obj

if True == tmp12387 {
tmp12386 := GConsP(__e, V3662)

var ifres12383 Obj

if True == tmp12386 {
tmp12384 := GTl(__e, V3662)

tmp12385 := GEq(__e, Nil, tmp12384)

ifres12383 = tmp12385


} else {
ifres12383 = False


}

ifres12382 = ifres12383


} else {
ifres12382 = False


}

if True == ifres12382 {
tmp12362 := GHd(__e, V3662)

tmp12363 := Call2(__e, SymFn(symshen_4passive_1variables), tmp12362, V3658)


let__11595 := tmp12363
_ = let__11595

tmp12364 := GHd(__e, V3662)

tmp12365 := Call2(__e, SymFn(symshen_4remove_1bystanders), V3658, tmp12364)


let__11596 := tmp12365
_ = let__11596

tmp12366 := GHd(__e, V3662)

tmp12367 := Call4(__e, SymFn(symshen_4specialise_1member), tmp12366, V3659, let__11596, let__11595)


tmp12368 := Call5(__e, SymFn(symshen_4side_1conditions_1_6goals), Nil, V3658, V3659, V3660, Nil)


return GCons(__e, tmp12367, tmp12368)


} else {
tmp12380 := GConsP(__e, V3662)

if True == tmp12380 {
tmp12369 := Call1(__e, SymFn(symgensym), symNewAssumptions)


let__11597 := tmp12369
_ = let__11597

tmp12370 := GHd(__e, V3662)

tmp12371 := Call2(__e, SymFn(symshen_4passive_1variables), tmp12370, V3658)


let__11598 := tmp12371
_ = let__11598

tmp12372 := GHd(__e, V3662)

tmp12373 := Call2(__e, SymFn(symshen_4remove_1bystanders), V3658, tmp12372)


let__11599 := tmp12373
_ = let__11599

tmp12374 := GHd(__e, V3662)

tmp12375 := Call5(__e, SymFn(symshen_4specialise_1consume), tmp12374, V3659, let__11599, let__11598, let__11597)


tmp12376 := Call2(__e, SymFn(symappend), V3658, let__11598)


tmp12377 := GTl(__e, V3662)

tmp12378 := Call5(__e, SymFn(symshen_4rule_1_6body), tmp12376, let__11597, V3660, V3661, tmp12377)


return GCons(__e, tmp12375, tmp12378)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4rule_1_6body)
}


}


}


panic("unreachable")
})

tmp12390 := Call2(__e, ns2_1set, symshen_4rule_1_6body, tmp12361)


_ = tmp12390

tmp12391 := MakeNative4(func(__e *ControlFlow, V3668, V3669, V3670, V3671 Obj) Obj {
tmp12392 := Call1(__e, SymFn(symgensym), symshen_4member)


let__11600 := tmp12392
_ = let__11600

tmp12393 := Call4(__e, SymFn(symshen_4member_1clause), let__11600, V3668, V3670, V3671)


let__11601 := tmp12393
_ = let__11601

tmp12394 := Call2(__e, SymFn(symappend), V3670, V3671)


tmp12395 := GCons(__e, V3669, tmp12394)

return GCons(__e, let__11600, tmp12395)


panic("unreachable")
})

tmp12396 := Call2(__e, ns2_1set, symshen_4specialise_1member, tmp12391)


_ = tmp12396

tmp12397 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V3676 := __self1
_ = V3676
V3677 := __self2
_ = V3677
tmp12410 := GEq(__e, Nil, V3676)

if True == tmp12410 {
return Nil
} else {
tmp12408 := GConsP(__e, V3676)

var ifres12405 Obj

if True == tmp12408 {
tmp12406 := GHd(__e, V3676)

tmp12407 := Call2(__e, SymFn(symshen_4occurs_1check_2), tmp12406, V3677)


ifres12405 = tmp12407


} else {
ifres12405 = False


}

if True == ifres12405 {
tmp12398 := GHd(__e, V3676)

tmp12399 := GTl(__e, V3676)

tmp12400 := Call2(__e, SymFn(symshen_4remove_1bystanders), tmp12399, V3677)


return GCons(__e, tmp12398, tmp12400)


} else {
tmp12403 := GConsP(__e, V3676)

if True == tmp12403 {
tmp12401 := GTl(__e, V3676)

if SymFn(symshen_4remove_1bystanders) == __self {
__self1, __self2 = tmp12401, V3677
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4remove_1bystanders), tmp12401, V3677)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4remove_1bystanders)
}


}


}


panic("unreachable")
})
return __self
})()

tmp12411 := Call2(__e, ns2_1set, symshen_4remove_1bystanders, tmp12397)


_ = tmp12411

tmp12412 := MakeNative4(func(__e *ControlFlow, V3678, V3679, V3680, V3681 Obj) Obj {
tmp12413 := Call1(__e, SymFn(symlength), V3681)


tmp12414 := Call1(__e, SymFn(symshen_4nvars), tmp12413)


let__11602 := tmp12414
_ = let__11602

tmp12415 := Call1(__e, SymFn(symshen_4macro_1_8ch), V3679)


tmp12416 := GCons(__e, sym__, Nil)

tmp12417 := GCons(__e, tmp12415, tmp12416)

tmp12418 := GCons(__e, symcons, tmp12417)

tmp12419 := GCons(__e, tmp12418, Nil)

tmp12420 := GCons(__e, sym_1, tmp12419)

tmp12421 := GCons(__e, tmp12420, Nil)

tmp12422 := GCons(__e, sym_5_1_1, Nil)

tmp12423 := Call2(__e, SymFn(symshen_4passive_1bind), V3681, let__11602)


tmp12424 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

tmp12425 := GCons(__e, tmp12424, Nil)

tmp12426 := Call2(__e, SymFn(symappend), tmp12423, tmp12425)


tmp12427 := Call2(__e, SymFn(symappend), tmp12422, tmp12426)


tmp12428 := Call2(__e, SymFn(symappend), let__11602, tmp12427)


tmp12429 := Call2(__e, SymFn(symappend), V3680, tmp12428)


tmp12430 := Call2(__e, SymFn(symappend), tmp12421, tmp12429)


let__11603 := tmp12430
_ = let__11603

tmp12431 := Call1(__e, SymFn(symgensym), symHypotheses)


let__11605 := tmp12431
_ = let__11605

tmp12432 := Call2(__e, SymFn(symappend), V3680, V3681)


let__11606 := tmp12432
_ = let__11606

tmp12433 := GCons(__e, let__11605, Nil)

tmp12434 := GCons(__e, sym__, tmp12433)

tmp12435 := GCons(__e, symcons, tmp12434)

tmp12436 := GCons(__e, tmp12435, Nil)

tmp12437 := GCons(__e, sym_1, tmp12436)

tmp12438 := GCons(__e, tmp12437, Nil)

tmp12439 := Call2(__e, SymFn(symappend), tmp12438, let__11606)


let__11607 := tmp12439
_ = let__11607

tmp12440 := GCons(__e, let__11605, let__11606)

tmp12441 := GCons(__e, V3678, tmp12440)

tmp12442 := GCons(__e, tmp12441, Nil)

let__11608 := tmp12442
_ = let__11608

tmp12443 := GCons(__e, sym_5_1_1, Nil)

tmp12444 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

tmp12445 := GCons(__e, tmp12444, Nil)

tmp12446 := Call2(__e, SymFn(symappend), let__11608, tmp12445)


tmp12447 := Call2(__e, SymFn(symappend), tmp12443, tmp12446)


tmp12448 := Call2(__e, SymFn(symappend), let__11607, tmp12447)


let__11604 := tmp12448
_ = let__11604

tmp12449 := Call2(__e, SymFn(symappend), let__11603, let__11604)


tmp12450 := GCons(__e, V3678, tmp12449)

tmp12451 := GCons(__e, symdefprolog, tmp12450)

let__11609 := tmp12451
_ = let__11609

return TailCall1(__e, SymFn(symeval), let__11609)


panic("unreachable")
})

tmp12452 := Call2(__e, ns2_1set, symshen_4member_1clause, tmp12412)


_ = tmp12452

tmp12453 := MakeNative1(func(__e *ControlFlow, V3690 Obj) Obj {
tmp12458 := GEq(__e, MakeInteger(0), V3690)

if True == tmp12458 {
return Nil
} else {
tmp12454 := Call1(__e, SymFn(symgensym), symNewV)


tmp12456 := Call1(__e, SymFn(symshen_4nvars), GSub(__e, V3690, MakeInteger(1)))


return GCons(__e, tmp12454, tmp12456)


}


panic("unreachable")
})

tmp12459 := Call2(__e, ns2_1set, symshen_4nvars, tmp12453)


_ = tmp12459

tmp12460 := MakeNative2(func(__e *ControlFlow, V3691, V3692 Obj) Obj {
tmp12476 := GEq(__e, Nil, V3691)

var ifres12474 Obj

if True == tmp12476 {
tmp12475 := GEq(__e, Nil, V3692)

ifres12474 = tmp12475


} else {
ifres12474 = False


}

if True == ifres12474 {
return Nil
} else {
tmp12472 := GConsP(__e, V3691)

var ifres12470 Obj

if True == tmp12472 {
tmp12471 := GConsP(__e, V3692)

ifres12470 = tmp12471


} else {
ifres12470 = False


}

if True == ifres12470 {
tmp12461 := GHd(__e, V3692)

tmp12462 := GHd(__e, V3691)

tmp12463 := GCons(__e, tmp12462, Nil)

tmp12464 := GCons(__e, tmp12461, tmp12463)

tmp12465 := GCons(__e, symbind, tmp12464)

tmp12466 := GTl(__e, V3691)

tmp12467 := GTl(__e, V3692)

tmp12468 := Call2(__e, SymFn(symshen_4passive_1bind), tmp12466, tmp12467)


return GCons(__e, tmp12465, tmp12468)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4passive_1bind)
}


}


panic("unreachable")
})

tmp12477 := Call2(__e, ns2_1set, symshen_4passive_1bind, tmp12460)


_ = tmp12477

tmp12478 := MakeNative5(func(__e *ControlFlow, V3693, V3694, V3695, V3696, V3697 Obj) Obj {
tmp12479 := Call1(__e, SymFn(symgensym), symshen_4consume)


let__11610 := tmp12479
_ = let__11610

tmp12480 := Call5(__e, SymFn(symshen_4consume_1clause), let__11610, V3693, V3695, V3696, V3697)


let__11611 := tmp12480
_ = let__11611

tmp12481 := Call2(__e, SymFn(symappend), V3695, V3696)


tmp12482 := GCons(__e, V3697, tmp12481)

tmp12483 := GCons(__e, V3694, tmp12482)

return GCons(__e, let__11610, tmp12483)


panic("unreachable")
})

tmp12484 := Call2(__e, ns2_1set, symshen_4specialise_1consume, tmp12478)


_ = tmp12484

tmp12485 := MakeNative5(func(__e *ControlFlow, V3700, V3701, V3702, V3703, V3704 Obj) Obj {
tmp12486 := Call1(__e, SymFn(symlength), V3703)


tmp12487 := Call1(__e, SymFn(symshen_4nvars), tmp12486)


let__11612 := tmp12487
_ = let__11612

tmp12488 := Call1(__e, SymFn(symgensym), symAssumption)


let__11613 := tmp12488
_ = let__11613

tmp12489 := Call1(__e, SymFn(symshen_4macro_1_8ch), V3701)


tmp12490 := GCons(__e, let__11613, Nil)

tmp12491 := GCons(__e, tmp12489, tmp12490)

tmp12492 := GCons(__e, symcons, tmp12491)

tmp12493 := GCons(__e, tmp12492, Nil)

tmp12494 := GCons(__e, sym_1, tmp12493)

tmp12495 := GCons(__e, sym_5_1_1, Nil)

tmp12496 := Call2(__e, SymFn(symshen_4passive_1bind), V3703, let__11612)


tmp12497 := GCons(__e, let__11613, Nil)

tmp12498 := GCons(__e, V3704, tmp12497)

tmp12499 := GCons(__e, symbind, tmp12498)

tmp12500 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

tmp12501 := GCons(__e, tmp12500, Nil)

tmp12502 := GCons(__e, tmp12499, tmp12501)

tmp12503 := Call2(__e, SymFn(symappend), tmp12496, tmp12502)


tmp12504 := Call2(__e, SymFn(symappend), tmp12495, tmp12503)


tmp12505 := Call2(__e, SymFn(symappend), let__11612, tmp12504)


tmp12506 := Call2(__e, SymFn(symappend), V3702, tmp12505)


tmp12507 := GCons(__e, V3704, tmp12506)

tmp12508 := GCons(__e, tmp12494, tmp12507)

let__11614 := tmp12508
_ = let__11614

tmp12509 := Call1(__e, SymFn(symgensym), symHypotheses)


let__11616 := tmp12509
_ = let__11616

tmp12510 := Call2(__e, SymFn(symappend), V3702, V3703)


let__11617 := tmp12510
_ = let__11617

tmp12511 := Call1(__e, SymFn(symgensym), symAssumptions)


let__11618 := tmp12511
_ = let__11618

tmp12512 := GCons(__e, let__11616, Nil)

tmp12513 := GCons(__e, let__11613, tmp12512)

tmp12514 := GCons(__e, symcons, tmp12513)

tmp12515 := GCons(__e, tmp12514, Nil)

tmp12516 := GCons(__e, sym_1, tmp12515)

tmp12517 := GCons(__e, V3704, Nil)

tmp12518 := GCons(__e, let__11618, tmp12517)

tmp12519 := GCons(__e, symcons, tmp12518)

tmp12520 := GCons(__e, tmp12519, let__11617)

tmp12521 := GCons(__e, tmp12516, tmp12520)

let__11619 := tmp12521
_ = let__11619

tmp12522 := GCons(__e, let__11613, Nil)

tmp12523 := GCons(__e, let__11618, tmp12522)

tmp12524 := GCons(__e, symbind, tmp12523)

tmp12525 := GCons(__e, V3704, let__11617)

tmp12526 := GCons(__e, let__11616, tmp12525)

tmp12527 := GCons(__e, V3700, tmp12526)

tmp12528 := GCons(__e, tmp12527, Nil)

tmp12529 := GCons(__e, tmp12524, tmp12528)

let__11620 := tmp12529
_ = let__11620

tmp12530 := GCons(__e, sym_5_1_1, Nil)

tmp12531 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

tmp12532 := GCons(__e, tmp12531, Nil)

tmp12533 := Call2(__e, SymFn(symappend), let__11620, tmp12532)


tmp12534 := Call2(__e, SymFn(symappend), tmp12530, tmp12533)


tmp12535 := Call2(__e, SymFn(symappend), let__11619, tmp12534)


let__11615 := tmp12535
_ = let__11615

tmp12536 := Call2(__e, SymFn(symappend), let__11614, let__11615)


tmp12537 := GCons(__e, V3700, tmp12536)

tmp12538 := GCons(__e, symdefprolog, tmp12537)

let__11621 := tmp12538
_ = let__11621

return TailCall1(__e, SymFn(symeval), let__11621)


panic("unreachable")
})

tmp12539 := Call2(__e, ns2_1set, symshen_4consume_1clause, tmp12485)


_ = tmp12539

tmp12540 := MakeNative2(func(__e *ControlFlow, V3715, V3716 Obj) Obj {
tmp12541 := Call1(__e, SymFn(symshen_4extract_1vars), V3715)


return TailCall2(__e, SymFn(symdifference), tmp12541, V3716)


panic("unreachable")
})

tmp12542 := Call2(__e, ns2_1set, symshen_4passive_1variables, tmp12540)


_ = tmp12542

tmp12543 := (func() Obj {
var __self Obj
__self = MakeNative5(func(__e *ControlFlow, __self1, __self2, __self3, __self4, __self5 Obj) Obj {
__selftop:
V3721 := __self1
_ = V3721
V3722 := __self2
_ = V3722
V3723 := __self3
_ = V3723
V3724 := __self4
_ = V3724
V3725 := __self5
_ = V3725
tmp12677 := GEq(__e, Nil, V3724)

if True == tmp12677 {
return TailCall3(__e, SymFn(symshen_4premises_1_6goals), V3721, V3723, V3725)
} else {
tmp12675 := GConsP(__e, V3724)

var ifres12659 Obj

if True == tmp12675 {
tmp12673 := GHd(__e, V3724)

tmp12674 := GConsP(__e, tmp12673)

var ifres12660 Obj

if True == tmp12674 {
tmp12670 := GHd(__e, V3724)

tmp12671 := GHd(__e, tmp12670)

tmp12672 := GEq(__e, symif, tmp12671)

var ifres12661 Obj

if True == tmp12672 {
tmp12667 := GHd(__e, V3724)

tmp12668 := GTl(__e, tmp12667)

tmp12669 := GConsP(__e, tmp12668)

var ifres12662 Obj

if True == tmp12669 {
tmp12663 := GHd(__e, V3724)

tmp12664 := GTl(__e, tmp12663)

tmp12665 := GTl(__e, tmp12664)

tmp12666 := GEq(__e, Nil, tmp12665)

ifres12662 = tmp12666


} else {
ifres12662 = False


}

ifres12661 = ifres12662


} else {
ifres12661 = False


}

ifres12660 = ifres12661


} else {
ifres12660 = False


}

ifres12659 = ifres12660


} else {
ifres12659 = False


}

if True == ifres12659 {
tmp12544 := GHd(__e, V3724)

tmp12545 := GTl(__e, tmp12544)

tmp12546 := GCons(__e, symwhen, tmp12545)

tmp12547 := GTl(__e, V3724)

tmp12548 := Call5(__e, SymFn(symshen_4side_1conditions_1_6goals), V3721, V3722, V3723, tmp12547, V3725)


return GCons(__e, tmp12546, tmp12548)


} else {
tmp12657 := GConsP(__e, V3724)

var ifres12635 Obj

if True == tmp12657 {
tmp12655 := GHd(__e, V3724)

tmp12656 := GConsP(__e, tmp12655)

var ifres12636 Obj

if True == tmp12656 {
tmp12652 := GHd(__e, V3724)

tmp12653 := GHd(__e, tmp12652)

tmp12654 := GEq(__e, symlet, tmp12653)

var ifres12637 Obj

if True == tmp12654 {
tmp12649 := GHd(__e, V3724)

tmp12650 := GTl(__e, tmp12649)

tmp12651 := GConsP(__e, tmp12650)

var ifres12638 Obj

if True == tmp12651 {
tmp12645 := GHd(__e, V3724)

tmp12646 := GTl(__e, tmp12645)

tmp12647 := GTl(__e, tmp12646)

tmp12648 := GConsP(__e, tmp12647)

var ifres12639 Obj

if True == tmp12648 {
tmp12640 := GHd(__e, V3724)

tmp12641 := GTl(__e, tmp12640)

tmp12642 := GTl(__e, tmp12641)

tmp12643 := GTl(__e, tmp12642)

tmp12644 := GEq(__e, Nil, tmp12643)

ifres12639 = tmp12644


} else {
ifres12639 = False


}

ifres12638 = ifres12639


} else {
ifres12638 = False


}

ifres12637 = ifres12638


} else {
ifres12637 = False


}

ifres12636 = ifres12637


} else {
ifres12636 = False


}

ifres12635 = ifres12636


} else {
ifres12635 = False


}

if True == ifres12635 {
tmp12564 := GHd(__e, V3724)

tmp12565 := GTl(__e, tmp12564)

tmp12566 := GHd(__e, tmp12565)

tmp12567 := Call2(__e, SymFn(symelement_2), tmp12566, V3722)


if True == tmp12567 {
tmp12549 := GHd(__e, V3724)

tmp12550 := GTl(__e, tmp12549)

tmp12551 := GCons(__e, symis_b, tmp12550)

tmp12552 := GTl(__e, V3724)

tmp12553 := Call5(__e, SymFn(symshen_4side_1conditions_1_6goals), V3721, V3722, V3723, tmp12552, V3725)


return GCons(__e, tmp12551, tmp12553)


} else {
tmp12554 := GHd(__e, V3724)

tmp12555 := GTl(__e, tmp12554)

tmp12556 := GCons(__e, symbind, tmp12555)

tmp12557 := GHd(__e, V3724)

tmp12558 := GTl(__e, tmp12557)

tmp12559 := GHd(__e, tmp12558)

tmp12560 := GCons(__e, tmp12559, V3722)

tmp12561 := GTl(__e, V3724)

tmp12562 := Call5(__e, SymFn(symshen_4side_1conditions_1_6goals), V3721, tmp12560, V3723, tmp12561, V3725)


return GCons(__e, tmp12556, tmp12562)


}


} else {
tmp12633 := GConsP(__e, V3724)

var ifres12617 Obj

if True == tmp12633 {
tmp12631 := GHd(__e, V3724)

tmp12632 := GConsP(__e, tmp12631)

var ifres12618 Obj

if True == tmp12632 {
tmp12628 := GHd(__e, V3724)

tmp12629 := GHd(__e, tmp12628)

tmp12630 := GEq(__e, symctxt, tmp12629)

var ifres12619 Obj

if True == tmp12630 {
tmp12625 := GHd(__e, V3724)

tmp12626 := GTl(__e, tmp12625)

tmp12627 := GConsP(__e, tmp12626)

var ifres12620 Obj

if True == tmp12627 {
tmp12621 := GHd(__e, V3724)

tmp12622 := GTl(__e, tmp12621)

tmp12623 := GTl(__e, tmp12622)

tmp12624 := GEq(__e, Nil, tmp12623)

ifres12620 = tmp12624


} else {
ifres12620 = False


}

ifres12619 = ifres12620


} else {
ifres12619 = False


}

ifres12618 = ifres12619


} else {
ifres12618 = False


}

ifres12617 = ifres12618


} else {
ifres12617 = False


}

if True == ifres12617 {
tmp12593 := GHd(__e, V3724)

tmp12594 := GTl(__e, tmp12593)

tmp12595 := GHd(__e, tmp12594)

tmp12596 := Call2(__e, SymFn(symelement_2), tmp12595, V3722)


if True == tmp12596 {
tmp12568 := GHd(__e, V3724)

tmp12569 := GTl(__e, tmp12568)

tmp12570 := GHd(__e, tmp12569)

tmp12571 := GCons(__e, tmp12570, V3721)

tmp12572 := GTl(__e, V3724)

if SymFn(symshen_4side_1conditions_1_6goals) == __self {
__self1, __self2, __self3, __self4, __self5 = tmp12571, V3722, V3723, tmp12572, V3725
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4side_1conditions_1_6goals), tmp12571, V3722, V3723, tmp12572, V3725)


} else {
tmp12573 := GHd(__e, V3724)

tmp12574 := GTl(__e, tmp12573)

tmp12575 := GHd(__e, tmp12574)

tmp12576 := GCons(__e, V3723, Nil)

tmp12577 := GCons(__e, tmp12575, tmp12576)

tmp12578 := GCons(__e, symbind, tmp12577)

tmp12579 := GHd(__e, V3724)

tmp12580 := GTl(__e, tmp12579)

tmp12581 := GHd(__e, tmp12580)

tmp12582 := GCons(__e, tmp12581, V3721)

tmp12583 := GHd(__e, V3724)

tmp12584 := GTl(__e, tmp12583)

tmp12585 := GHd(__e, tmp12584)

tmp12586 := GCons(__e, tmp12585, V3722)

tmp12587 := GHd(__e, V3724)

tmp12588 := GTl(__e, tmp12587)

tmp12589 := GHd(__e, tmp12588)

tmp12590 := GTl(__e, V3724)

tmp12591 := Call5(__e, SymFn(symshen_4side_1conditions_1_6goals), tmp12582, tmp12586, tmp12589, tmp12590, V3725)


return GCons(__e, tmp12578, tmp12591)


}


} else {
tmp12615 := GConsP(__e, V3724)

var ifres12599 Obj

if True == tmp12615 {
tmp12613 := GHd(__e, V3724)

tmp12614 := GConsP(__e, tmp12613)

var ifres12600 Obj

if True == tmp12614 {
tmp12610 := GHd(__e, V3724)

tmp12611 := GHd(__e, tmp12610)

tmp12612 := GEq(__e, symsqts, tmp12611)

var ifres12601 Obj

if True == tmp12612 {
tmp12607 := GHd(__e, V3724)

tmp12608 := GTl(__e, tmp12607)

tmp12609 := GConsP(__e, tmp12608)

var ifres12602 Obj

if True == tmp12609 {
tmp12603 := GHd(__e, V3724)

tmp12604 := GTl(__e, tmp12603)

tmp12605 := GTl(__e, tmp12604)

tmp12606 := GEq(__e, Nil, tmp12605)

ifres12602 = tmp12606


} else {
ifres12602 = False


}

ifres12601 = ifres12602


} else {
ifres12601 = False


}

ifres12600 = ifres12601


} else {
ifres12600 = False


}

ifres12599 = ifres12600


} else {
ifres12599 = False


}

if True == ifres12599 {
tmp12597 := GTl(__e, V3724)

if SymFn(symshen_4side_1conditions_1_6goals) == __self {
__self1, __self2, __self3, __self4, __self5 = V3721, V3722, V3723, tmp12597, V3725
__e.Tick()
goto __selftop
}
return TailCall5(__e, SymFn(symshen_4side_1conditions_1_6goals), V3721, V3722, V3723, tmp12597, V3725)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4side_1conditions_1_6goals)
}


}


}


}


}


panic("unreachable")
})
return __self
})()

tmp12678 := Call2(__e, ns2_1set, symshen_4side_1conditions_1_6goals, tmp12543)


_ = tmp12678

tmp12679 := MakeNative3(func(__e *ControlFlow, V3730, V3731, V3732 Obj) Obj {
tmp12724 := GEq(__e, Nil, V3732)

if True == tmp12724 {
tmp12680 := PrimGuard1(__e, symintern, PrimIntern, MakeString(";"))

return GCons(__e, tmp12680, Nil)


} else {
tmp12722 := GConsP(__e, V3732)

var ifres12719 Obj

if True == tmp12722 {
tmp12720 := GHd(__e, V3732)

tmp12721 := GEq(__e, sym_b, tmp12720)

ifres12719 = tmp12721


} else {
ifres12719 = False


}

if True == ifres12719 {
tmp12681 := GTl(__e, V3732)

tmp12682 := Call3(__e, SymFn(symshen_4premises_1_6goals), V3730, V3731, tmp12681)


return GCons(__e, sym_b, tmp12682)


} else {
tmp12717 := GConsP(__e, V3732)

var ifres12714 Obj

if True == tmp12717 {
tmp12715 := GHd(__e, V3732)

tmp12716 := GEq(__e, symfail, tmp12715)

ifres12714 = tmp12716


} else {
ifres12714 = False


}

if True == ifres12714 {
tmp12683 := GCons(__e, False, Nil)

tmp12684 := GCons(__e, symwhen, tmp12683)

tmp12685 := GTl(__e, V3732)

tmp12686 := Call3(__e, SymFn(symshen_4premises_1_6goals), V3730, V3731, tmp12685)


return GCons(__e, tmp12684, tmp12686)


} else {
tmp12712 := GConsP(__e, V3732)

var ifres12700 Obj

if True == tmp12712 {
tmp12710 := GHd(__e, V3732)

tmp12711 := GConsP(__e, tmp12710)

var ifres12701 Obj

if True == tmp12711 {
tmp12707 := GHd(__e, V3732)

tmp12708 := GTl(__e, tmp12707)

tmp12709 := GConsP(__e, tmp12708)

var ifres12702 Obj

if True == tmp12709 {
tmp12703 := GHd(__e, V3732)

tmp12704 := GTl(__e, tmp12703)

tmp12705 := GTl(__e, tmp12704)

tmp12706 := GEq(__e, Nil, tmp12705)

ifres12702 = tmp12706


} else {
ifres12702 = False


}

ifres12701 = ifres12702


} else {
ifres12701 = False


}

ifres12700 = ifres12701


} else {
ifres12700 = False


}

if True == ifres12700 {
tmp12687 := GHd(__e, V3732)

tmp12688 := GTl(__e, tmp12687)

tmp12689 := GHd(__e, tmp12688)

tmp12690 := Call1(__e, SymFn(symshen_4macro_1_8c), tmp12689)


tmp12691 := GHd(__e, V3732)

tmp12692 := GHd(__e, tmp12691)

tmp12693 := Call3(__e, SymFn(symshen_4construct_1context), V3730, tmp12692, V3731)


tmp12694 := GCons(__e, tmp12693, Nil)

tmp12695 := GCons(__e, tmp12690, tmp12694)

tmp12696 := GCons(__e, symshen_4system_1S, tmp12695)

tmp12697 := GTl(__e, V3732)

tmp12698 := Call3(__e, SymFn(symshen_4premises_1_6goals), V3730, V3731, tmp12697)


return GCons(__e, tmp12696, tmp12698)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4premises_1_6goals)
}


}


}


}


panic("unreachable")
})

tmp12725 := Call2(__e, ns2_1set, symshen_4premises_1_6goals, tmp12679)


_ = tmp12725

tmp12726 := MakeNative3(func(__e *ControlFlow, V3736, V3737, V3738 Obj) Obj {
tmp12744 := GEq(__e, Nil, V3737)

if True == tmp12744 {
return V3738
} else {
tmp12742 := GConsP(__e, V3737)

var ifres12736 Obj

if True == tmp12742 {
tmp12740 := GTl(__e, V3737)

tmp12741 := GEq(__e, Nil, tmp12740)

var ifres12737 Obj

if True == tmp12741 {
tmp12738 := GHd(__e, V3737)

tmp12739 := Call2(__e, SymFn(symelement_2), tmp12738, V3736)


ifres12737 = tmp12739


} else {
ifres12737 = False


}

ifres12736 = ifres12737


} else {
ifres12736 = False


}

if True == ifres12736 {
return GHd(__e, V3737)
} else {
tmp12734 := GConsP(__e, V3737)

if True == tmp12734 {
tmp12727 := GHd(__e, V3737)

tmp12728 := Call1(__e, SymFn(symshen_4macro_1_8c), tmp12727)


tmp12729 := GTl(__e, V3737)

tmp12730 := Call3(__e, SymFn(symshen_4construct_1context), V3736, tmp12729, V3738)


tmp12731 := GCons(__e, tmp12730, Nil)

tmp12732 := GCons(__e, tmp12728, tmp12731)

return GCons(__e, symcons, tmp12732)


} else {
return TailCall1(__e, SymFn(symshen_4f_1error), symshen_4construct_1context)
}


}


}


panic("unreachable")
})

tmp12745 := Call2(__e, ns2_1set, symshen_4construct_1context, tmp12726)


_ = tmp12745

tmp12746 := MakeNative1(func(__e *ControlFlow, V3739 Obj) Obj {
tmp12747 := MakeNative1(func(__e *ControlFlow, Z3741 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4intern_1type), Z3741)
panic("unreachable")
})

tmp12748 := Call2(__e, SymFn(symmap), tmp12747, V3739)


let__11622 := tmp12748
_ = let__11622

tmp12749 := GValue(__e, symshen_4_ddatatypes_d)

let__11623 := tmp12749
_ = let__11623

tmp12750 := Call2(__e, SymFn(symshen_4remove_1datatypes), let__11622, let__11623)


let__11624 := tmp12750
_ = let__11624

tmp12751 := PrimGuard2(__e, symset, PrimSet, symshen_4_ddatatypes_d, let__11624)

let__11625 := tmp12751
_ = let__11625

return TailCall1(__e, SymFn(symshen_4show_1datatypes), let__11625)


panic("unreachable")
})

tmp12752 := Call2(__e, ns2_1set, sympreclude, tmp12746)


_ = tmp12752

tmp12753 := (func() Obj {
var __self Obj
__self = MakeNative2(func(__e *ControlFlow, __self1, __self2 Obj) Obj {
__selftop:
V3749 := __self1
_ = V3749
V3750 := __self2
_ = V3750
tmp12760 := GEq(__e, Nil, V3749)

if True == tmp12760 {
return V3750
} else {
tmp12758 := GConsP(__e, V3749)

if True == tmp12758 {
tmp12754 := GTl(__e, V3749)

tmp12755 := GHd(__e, V3749)

tmp12756 := Call2(__e, SymFn(symshen_4unassoc), tmp12755, V3750)


if SymFn(symshen_4remove_1datatypes) == __self {
__self1, __self2 = tmp12754, tmp12756
__e.Tick()
goto __selftop
}
return TailCall2(__e, SymFn(symshen_4remove_1datatypes), tmp12754, tmp12756)


} else {
return PrimGuard1(__e, symsimple_1error, PrimSimpleError, MakeString("implementation error in shen.remove-datatypes"))
}


}


panic("unreachable")
})
return __self
})()

tmp12761 := Call2(__e, ns2_1set, symshen_4remove_1datatypes, tmp12753)


_ = tmp12761

tmp12762 := MakeNative1(func(__e *ControlFlow, V3751 Obj) Obj {
tmp12763 := MakeNative1(func(__e *ControlFlow, Z3752 Obj) Obj {
return GHd(__e, Z3752)
panic("unreachable")
})

return TailCall2(__e, SymFn(symmap), tmp12763, V3751)


panic("unreachable")
})

tmp12764 := Call2(__e, ns2_1set, symshen_4show_1datatypes, tmp12762)


_ = tmp12764

tmp12765 := MakeNative1(func(__e *ControlFlow, V3753 Obj) Obj {
tmp12766 := MakeNative1(func(__e *ControlFlow, Z3755 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4intern_1type), Z3755)
panic("unreachable")
})

tmp12767 := Call2(__e, SymFn(symmap), tmp12766, V3753)


let__11626 := tmp12767
_ = let__11626

tmp12768 := MakeNative1(func(__e *ControlFlow, Z3757 Obj) Obj {
tmp12769 := Call1(__e, SymFn(symfn), Z3757)


return TailCall2(__e, SymFn(symshen_4remember_1datatype), Z3757, tmp12769)


panic("unreachable")
})

tmp12770 := Call2(__e, SymFn(symmap), tmp12768, let__11626)


let__11627 := tmp12770
_ = let__11627

tmp12771 := GValue(__e, symshen_4_ddatatypes_d)

let__11628 := tmp12771
_ = let__11628

return TailCall1(__e, SymFn(symshen_4show_1datatypes), let__11628)


panic("unreachable")
})

tmp12772 := Call2(__e, ns2_1set, syminclude, tmp12765)


_ = tmp12772

tmp12773 := MakeNative1(func(__e *ControlFlow, V3759 Obj) Obj {
tmp12774 := PrimGuard2(__e, symset, PrimSet, symshen_4_ddatatypes_d, Nil)

let__11629 := tmp12774
_ = let__11629

tmp12775 := MakeNative1(func(__e *ControlFlow, Z3762 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4intern_1type), Z3762)
panic("unreachable")
})

tmp12776 := Call2(__e, SymFn(symmap), tmp12775, V3759)


let__11630 := tmp12776
_ = let__11630

tmp12777 := MakeNative1(func(__e *ControlFlow, Z3764 Obj) Obj {
tmp12778 := Call1(__e, SymFn(symfn), Z3764)


return TailCall2(__e, SymFn(symshen_4remember_1datatype), Z3764, tmp12778)


panic("unreachable")
})

tmp12779 := Call2(__e, SymFn(symmap), tmp12777, let__11630)


let__11631 := tmp12779
_ = let__11631

tmp12780 := GValue(__e, symshen_4_ddatatypes_d)

return TailCall1(__e, SymFn(symshen_4show_1datatypes), tmp12780)


panic("unreachable")
})

tmp12781 := Call2(__e, ns2_1set, sympreclude_1all_1but, tmp12773)


_ = tmp12781

tmp12782 := MakeNative1(func(__e *ControlFlow, V3765 Obj) Obj {
tmp12783 := MakeNative1(func(__e *ControlFlow, Z3767 Obj) Obj {
return TailCall1(__e, SymFn(symshen_4intern_1type), Z3767)
panic("unreachable")
})

tmp12784 := Call2(__e, SymFn(symmap), tmp12783, V3765)


let__11632 := tmp12784
_ = let__11632

tmp12785 := GValue(__e, symshen_4_dalldatatypes_d)

let__11633 := tmp12785
_ = let__11633

tmp12786 := Call2(__e, SymFn(symshen_4remove_1datatypes), let__11632, let__11633)


tmp12787 := PrimGuard2(__e, symset, PrimSet, symshen_4_ddatatypes_d, tmp12786)

let__11634 := tmp12787
_ = let__11634

return TailCall1(__e, SymFn(symshen_4show_1datatypes), let__11634)


panic("unreachable")
})

return TailCall2(__e, ns2_1set, syminclude_1all_1but, tmp12782)




panic("unreachable")
})

