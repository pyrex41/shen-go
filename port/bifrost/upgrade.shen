(target "sys.shen")

(insert-after bifrost-check-append append)
(define bifrost-check-append
  -> (= (append [1 2] [3]) [1 2 3]))

(insert-after bifrost-check-reverse reverse)
(define bifrost-check-reverse
  -> (= (reverse [1 2 3]) [3 2 1]))

(insert-after bifrost-check-map map)
(define bifrost-check-map
  -> (= (map (/. X (+ X 1)) [1 2]) [2 3]))

(insert-after bifrost-check-length length)
(define bifrost-check-length
  -> (= (length [a b c]) 3))

(insert-after (call if) bifrost-check-length)
(if (and (bifrost-check-append) (and (bifrost-check-reverse) (and (bifrost-check-map) (bifrost-check-length))))
    (output "BIFROST-PASS shen-go ~A~%" (version))
    (simple-error "shen-go kernel contract failed"))
