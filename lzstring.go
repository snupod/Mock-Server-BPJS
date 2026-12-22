package main

// LZString compressToEncodedURIComponent, kompatibel dengan library
// lz-string PHP yang dipakai proyek ini (library/lz-string).
// Port dari lz-string.js (MIT, pieroxy).

import "unicode/utf8"

const keyStrURISafe = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+-$"

type lzBitWriter struct {
	bitsPerChar int
	out         []byte
	dataVal     int
	dataPos     int
}

func (w *lzBitWriter) writeBit(bit int) {
	w.dataVal = (w.dataVal << 1) | bit
	if w.dataPos == w.bitsPerChar-1 {
		w.out = append(w.out, keyStrURISafe[w.dataVal])
		w.dataPos = 0
		w.dataVal = 0
	} else {
		w.dataPos++
	}
}

func (w *lzBitWriter) writeBits(value, numBits int) {
	for i := 0; i < numBits; i++ {
		w.writeBit(value & 1)
		value >>= 1
	}
}

func (w *lzBitWriter) flush() {
	for {
		w.dataVal <<= 1
		if w.dataPos == w.bitsPerChar-1 {
			w.out = append(w.out, keyStrURISafe[w.dataVal])
			break
		}
		w.dataPos++
	}
}

// compressToEncodedURIComponent memampatkan string menjadi format URI-safe
// yang bisa didekompresi decompressFromEncodedURIComponent.
func compressToEncodedURIComponent(input string) string {
	if input == "" {
		return ""
	}

	w := &lzBitWriter{bitsPerChar: 6}
	dict := map[string]int{}
	dictToCreate := map[string]bool{}
	dictSize := 3
	enlargeIn := 2
	numBits := 2
	wStr := ""

	emitChar := func(s string, create bool) {
		first, _ := utf8.DecodeRuneInString(s)
		code := int(first)
		if create {
			if code < 256 {
				w.writeBits(0, numBits)
				w.writeBits(code, 8)
			} else {
				w.writeBits(1, numBits)
				w.writeBits(code, 16)
			}
			enlargeIn--
			if enlargeIn == 0 {
				enlargeIn = 1 << numBits
				numBits++
			}
			delete(dictToCreate, s)
		} else {
			w.writeBits(dict[s], numBits)
		}
	}

	for _, r := range input {
		cs := string(r)
		if _, ok := dict[cs]; !ok {
			dict[cs] = dictSize
			dictSize++
			dictToCreate[cs] = true
		}
		wc := wStr + cs
		if _, ok := dict[wc]; ok {
			wStr = wc
			continue
		}
		emitChar(wStr, dictToCreate[wStr])
		enlargeIn--
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}
		dict[wc] = dictSize
		dictSize++
		wStr = cs
	}

	if wStr != "" {
		emitChar(wStr, dictToCreate[wStr])
		enlargeIn--
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}
	}

	// Penanda akhir stream
	w.writeBits(2, numBits)
	w.flush()

	return string(w.out)
}
