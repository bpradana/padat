; Each query negates an invariant. The expected result is unsat.
(set-logic ALL)
(declare-const limit Int)
(declare-const size Int)
(declare-const total Int)
(declare-const remaining Int)
(declare-const stored Int)
(declare-const at Int)
(declare-const literals Int)
(declare-const distance Int)
(declare-const count Int)
(declare-const written Int)
(declare-const step Int)

; header limits and subtraction are safe, and updating the total stays bounded
(push)
(assert (and (<= 0 total) (<= total limit) (<= limit 18446744073709551615)
             (<= 1 size) (<= size 1048576) (<= size (- limit total))))
(assert (or (< (- limit total) 0) (> (+ size total) limit)
            (> (+ size total) 18446744073709551615)))
(check-sat)
(pop)

; payload and scratch allocations are bounded by the validated decoded size
(push)
(assert (and (<= 1 size) (<= size 1048576) (<= 1 stored) (<= stored size)
             (<= 0 remaining) (<= remaining size)))
(assert (or (> stored 1048576) (> remaining 1048576)))
(check-sat)
(pop)

; a checked literal run advances without exceeding the allocated block
(push)
(assert (and (<= 0 at) (<= at size) (<= 0 literals) (<= literals (- size at))))
(assert (or (< (+ at literals) at) (> (+ at literals) size)))
(check-sat)
(pop)

; the initial piece of a match reads initialized history and fits the destination
(push)
(assert (and (<= 0 at) (<= at size) (<= 1 distance) (<= distance at)
             (<= 4 count) (<= count (- size at)) (= step (ite (< count distance) count distance))))
(assert (or (< (- at distance) 0) (> (+ (- at distance) step) at)
            (< step 1) (> (+ at step) size)))
(check-sat)
(pop)

; an overlapping match copy reduces its remaining-work ranking function
(push)
(assert (and (<= 1 written) (< written count) (<= (+ at count) size)
             (= step (ite (< written (- count written)) written (- count written)))))
(assert (or (<= step 0) (> step written) (> (+ written step) count)
            (> (+ at written step) size) (>= (- count (+ written step)) (- count written))))
(check-sat)
(pop)

; any successful frame increases the frame accounting, and framing <= archive
(push)
(assert (and (<= 0 total) (<= total limit) (<= 1 stored)
             (<= (+ limit 13 stored) 18446744073709551615)))
(assert (or (> (+ total 13) (+ limit 13 stored)) (<= (+ limit 13 stored) limit)))
(check-sat)
(pop)

; Huffman lookahead holds at most 19 bits with shifts in machine-word range
(push)
(assert (and (<= 0 remaining) (< remaining 12) (= size (+ remaining 8))))
(assert (or (> size 19) (< size 0) (>= size 32)))
(check-sat)
(pop)

; final zero padding has fewer than eight bits and never shifts by word width
(push)
(assert (and (<= 0 remaining) (< remaining 8)))
(assert (or (< remaining 0) (>= remaining 32)))
(check-sat)
(pop)

; the predictor lane count exhausts exactly its arithmetic progression of indices
(push)
(declare-const width Int)
(declare-const plane Int)
(declare-const laneLength Int)
(assert (and (or (= width 2) (= width 4) (= width 8)) (<= width size)
             (<= 0 plane) (< plane width)
             (= laneLength (div (- (+ size width) 1 plane) width))))
(assert (or (<= laneLength 0) (>= (+ plane (* (- laneLength 1) width)) size)
            (< (+ plane (* laneLength width)) size)))
(check-sat)
(pop)

; exact word reconstruction advances the modular sequence, including wrap
(push)
(declare-const startWord (_ BitVec 64))
(declare-const wordStep (_ BitVec 64))
(declare-const wordIndex (_ BitVec 64))
(assert (distinct
  (bvadd (bvadd startWord (bvmul wordIndex wordStep)) wordStep)
  (bvadd startWord (bvmul (bvadd wordIndex (_ bv1 64)) wordStep))))
(check-sat)
(pop)

; modular byte prediction is reversible for every input and predecessor
(push)
(declare-const sample (_ BitVec 8))
(declare-const prior (_ BitVec 8))
(assert (distinct sample (bvadd (bvsub sample prior) prior)))
(check-sat)
(pop)

; counterexample. Per-frame validation does not imply the member trailer is valid
(push)
(declare-const frame_crc_ok Bool)
(declare-const sha_ok Bool)
(assert frame_crc_ok)
(assert (not sha_ok))
(check-sat)
(get-value (frame_crc_ok sha_ok))
(pop)
