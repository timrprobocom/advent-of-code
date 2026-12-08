package main

import (
	"fmt"
	"strings"

	"aoc/tools"
	_ "embed"
)

var DEBUG bool = false
var TEST bool = false

var test = `
Seed: abcde
Password start: 60
Password length: 8`[1:]

//go:embed day08.txt
var live string

var seed string
var start int
var length int

func parse( data string ) {
	lines := strings.Split(data,"\n")
	_,seed,_ = strings.Cut(lines[0], ": ")
	_,s1,_ := strings.Cut(lines[1], ": ")
	_,s2,_ := strings.Cut(lines[2], ": ")
	start = tools.StrToInt(s1) - 1
	length = tools.StrToInt(s2)
}

// So, we figure out which repeat the character we want is in. 
// That's the same character as the reversed one in the previous repeat.
// We recursively go back to find the base letter.  One at a time.

func getNth( n int ) byte {
    L := len(seed)
    if n < L {
        return seed[n]
	}
    // Step s produces characters L + (s-1)*s//2 .. L + (s-1)*s//2 + s
    // which is formed from reversed(S[s-1:s+s-1]).
    // So each cycle through this reduces the length by sqrt.
	s := tools.Isqrt(n+n-L) - 1

    // s is a tiny bit short of the target, so bump s until the repeat includes
    // our sequence.

    for ! tools.Between(L+(s-1)*s/2, n, L+s*(s+1)/2) {
        s ++
	}

    // What is the index within this repeat?
    idx := n-L-(s-1)*s/2

    // What is the matching index in the previous repeat (counting from the back)?
    new_idx := s+s-2-idx

    if DEBUG {
		fmt.Println("n=",n,"s=",s,"idx=",idx,"new_idx=",new_idx)
	}
    return getNth(new_idx)
}

func getall(offset int) string {
	s := make([]byte,length)
	for i := range length {
		s[i] = getNth(start+offset+i)
	}
    return string(s)
}

func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)

	parse(input)

	var offset2 = 100000000000000;
	fmt.Println("Part 1:", getall(0))
	fmt.Println("Part 2:", getall(offset2))
}
