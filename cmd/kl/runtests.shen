(set *saved-home* (value *home-directory*))
(set *home-directory* (cn (value *saved-home*) "/kernel/43.7/tests"))
\\(cd "../../kernel/43.7/tests")
(load "runme.shen")
