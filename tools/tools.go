package tools

import (
	"os"
	"fmt"
	"errors"
	"strings"
	"strconv"
)

func Absorb(a ...any) (n int, err error) {
	return 0,nil
}

type Number interface {
	int | int8 | int16 | int32 | int64
}

func AbsInt[T Number](x T) T {
	return AbsDiffInt(x, 0)
}

func AbsDiffInt[T Number](x, y T) T {
	if x < y {
		return y - x
	}
	return x - y
}

func StartsWith(haystack string, needle string) bool {
	return len(haystack) >= len(needle) && haystack[0:len(needle)] == needle
}

// golang shock #1:  "append" modifies its parameters.
// This returns a new slice without that member.

func Remove(row []int, index int) []int {
	clone := append(row[:0:0], row...)
	return append(clone[0:index], clone[index+1:]...)
}

var DEBUG bool = false
var TEST bool = false

func Setup[T any](test T, live T) (bool, bool, T) {
	for _, arg := range os.Args {
		if arg == "debug" {
			DEBUG = true
		}
		if arg == "test" {
			TEST = true
		}
	}
	
	DEBUG = DEBUG || (os.Getenv("DEBUG") == "1");

	var input T
	if TEST {
		input = test
	} else {
		input = live
	}
	return TEST, DEBUG, input
}

func Count(haystack []int, needle int) int {
	count := 0
	for _, i := range haystack {
		if i == needle {
			count += 1
		}
	}
	return count
}

func CountIf[T any](haystack []T, criteria func(T) bool) int {
	count := 0
	for _, p := range haystack {
		if criteria(p) {
			count++
		}
	}
	return count
}

// Produce a matrix of ints from the input.

func GetNumbers[T Number](input string) [][]T {
	result := make([][]T, 0)
	var row []T
	var accum T
	var sign T = 1
	last := ' '
	for _, c := range input {
		switch c {
		case '\n':
			row = append(row, sign*accum)
			result = append(result, row)
			row = make([]T, 0)
			accum = 0
			sign = 1
			c = ' '
		case '+':
			sign = 1
		case '-':
			sign = -1
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			accum = accum*10 + T(c) - '0'
		default:
			if last != ' ' {
				row = append(row, sign*accum)
				accum = 0
				sign = 1
			}
			c = ' '
		}
		last = c
	}
	if len(row) > 0 {
		result = append(result, append(row, sign*accum))
	}
	return result
}

// Produce a matrix of just the integers from the input.

func GetPosNumbers[T Number](input string) [][]T {
	result := make([][]T, 0)
	var row []T
	var accum T
	last := ' '
	for _, c := range input {
		switch c {
		case '\n':
			row = append(row, accum)
			result = append(result, row)
			row = make([]T, 0)
			accum = 0
			last = ' '
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			accum = accum*10 + T(c) - '0'
			last = c
		default:
			if last != ' ' {
				row = append(row, accum)
				accum = 0
			}
			last = ' '
		}
	}
	if len(row) > 0 {
		result = append(result, append(row, accum))
	}
	return result
}

// Produce a list of ints from the input.  No grouping.

func GetRowNumbers[T Number](input string) []T {
	row := []T{}
	var accum T
	var sign T = 1
	last := ' '
	for _, c := range input+" " {
		switch c {
		case '+':
			sign = 1
		case '-':
			sign = -1
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			accum = accum*10 + T(c) - '0'
		default:
			if last != ' ' {
				row = append(row, sign*accum)
				accum = 0
				sign = 1
			}
			c = ' '
		}
		last = c
	}
	/*
	if last != ' ' {
		row = append(row, sign*accum)
	}
	*/
	return row
}

// How does the language not already have this

func Isdigit(s byte) bool {
	return s >= '0' && s <= '9'
}

// Is val within [lo,hi)?  Uses Python concept.

func Between[T Number](lo T, val T, hi T) bool {
	return (lo <= val) && (val < hi)
}

func Within[T Number](lo T, val T, hi T) bool {
	return (lo <= val) && (val <= hi)
}

func Repeat[T any](val T, count int) []T {
	result := make([]T, count, count)
	for i := 0; i < count; i++ {
		result[i] = val
	}
	return result
}

// Convert digits until we get a non-number.

func StrToInt(s string) int {
	accum := 0
	sign := 1
	for _, c := range s {
		if c == '+' {
			sign = 1
		} else if c == '-' {
			sign = -1
		} else if Isdigit(byte(c)) {
			accum = accum*10 + int(c) - '0'
		} else {
			break
		}
	}
	return sign * accum
}

func StrToInt64(s string) int64 {
	var accum int64 = 0
	sign := 1
	for _, c := range s {
		if c == '+' {
			sign = 1
		} else if c == '-' {
			sign = -1
		} else if Isdigit(byte(c)) {
			accum = accum*10 + int64(c) - '0'
		} else {
			break
		}
	}
	return int64(sign) * accum
}

func StrToBin(s string) int {
	val, _ := strconv.ParseInt(s, 2, 64)
	return int(val)
}

// Convert a set of numbers to a slice.

func SplitIntBy(s string, sep string) []int {
	var res []int
	for _, w := range strings.Split(s, sep) {
		if len(w) > 0 {
			if w[0] == '-' || Isdigit(byte(w[0])) {
				res = append(res, StrToInt(w))
			}
		}
	}
	return res
}

func SplitInt64By(s string, sep string) []int64 {
	var res []int64
	for _, w := range strings.Split(s, sep) {
		if len(w) > 0 {
			if w[0] == '-' || Isdigit(byte(w[0])) {
				res = append(res, StrToInt64(w))
			}
		}
	}
	return res
}

func SplitInt(s string) []int {
	return SplitIntBy(s, " ")
}

func SplitInt64(s string) []int64 {
	return SplitInt64By(s, " ")
}

func Sum[T Number](set []T) T {
	var sum T
	for _, n := range set {
		sum += n
	}
	return sum
}

func SumByte (set []byte) int {
	var sum int
	for _, n := range set {
		sum += int(n)
	}
	return sum
}

func Prod[T Number](set []T) T {
	var sum T = 1
	for _, n := range set {
		sum *= n
	}
	return sum
}

func Min[T Number](chunk []T) T {
	if len(chunk) == 0 {
		return 0
	}
	var minx T = chunk[0]
	for _, k := range chunk {
		minx = min(minx, k)
	}
	return minx
}

func Max[T Number](chunk []T) T {
	var maxx T = chunk[0]
	for _, k := range chunk {
		maxx = max(maxx, k)
	}
	return maxx
}

// Set intersection.

func Intersect[T comparable](m1 map[T]bool, m2 map[T]bool) map[T]bool {
	newx := make(map[T]bool)
	for k := range m1 {
		if m2[k] {
			newx[k] = true
		}
	}
	return newx
}

// Set union..

func UnionTo [T comparable](m1 map[T]bool, m2 map[T]bool) map[T]bool {
	for k := range m2 {
		m1[k] = true
	}
	return m1
}

// Python map tools.

/*
type Pair struct {
	K any
	V any
}

func Items[K comparable, V any]( m map[K]V ) []Pair {
	res := []Pair{}
	for k,v := range m {
		res = append( res, Pair{k,v} )
	}
	return res
}
*/

func Keys[K comparable, V any](m map[K]V) []K {
	res := []K{}
	for k, _ := range m {
		res = append(res, k)
	}
	return res
}

func Values[K comparable, V any](m map[K]V) []V {
	res := []V{}
	for _, v := range m {
		res = append(res, v)
	}
	return res
}

// Recursively finds and returns the greatest common divisor of a given integer.

func Gcd[T Number](a, b T) T {
	if b == 0 {
		return a
	}
	return Gcd(b, a%b)
}

// Lcm returns the lcm of two numbers using the fact that lcm(a,b) * gcd(a,b) = | a * b |

func Lcm[T Number](a, b T) T {
	return AbsInt(a * b / Gcd(a, b))
}

// How can this be so broken?

func Mod[T Number](a, b T) T {
	m := a % b
	if m < 0 {
		return b + m
	}
	return m
}

type Point struct {
	X int
	Y int
}

func (pt Point) Add(p2 Point) Point {
	return Point{pt.X + p2.X, pt.Y + p2.Y}
}

func (pt Point) Addi(dx int, dy int) Point {
	return Point{pt.X + dx, pt.Y + dy}
}

func (pt Point) Sub(p2 Point) Point {
	return Point{pt.X - p2.X, pt.Y - p2.Y}
}

func (pt Point) Left() Point {
	return Point{pt.Y, -pt.X}
}

func (pt Point) Right() Point {
	return Point{-pt.Y, pt.X}
}

func (pt Point) Back() Point {
	return Point{-pt.X, -pt.Y}
}

func (pt Point) ScaleBy(factor int) Point {
	return Point{pt.X*factor, pt.Y*factor}
}

func Mandist(pt1, pt2 Point) int {
	return AbsInt(pt1.X-pt2.X) + AbsInt(pt1.Y-pt2.Y)
}

func (pt Point) InRange(width int, height int) bool {
	return Between(0, pt.X, width) && Between(0, pt.Y, height)
}

func Span( points []Point ) (int,int,int,int) {
	minx := points[0].X
	maxx := points[0].X
	miny := points[0].Y
	maxy := points[0].Y
	for _,pt := range points {
		minx = min(minx, pt.X)
		maxx = max(maxx, pt.X)
		miny = min(miny, pt.Y)
		maxy = max(maxy, pt.Y)
	}
	return minx,maxx,miny,maxy
}

// Stack represents a LIFO (Last-In-First-Out) stack using a generic type T.
// Technically, it's a deque -- we push front, but pop front or back.

type Stack[T any] struct {
	items []T
}

// Push adds an element to the top of the stack.
func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop removes and returns the top element of the stack.
// Returns an error if the stack is empty.
func (s *Stack[T]) Pop() (T, error) {
	if s.IsEmpty() {
		var zero T // Returns the zero value of type T
		return zero, errors.New("stack is empty")
	}
	
	// Get the last item
	index := len(s.items) - 1
	item := s.items[index]
	
	// Prevent memory leaks: erase the element reference before reslicing
	var zero T
	s.items[index] = zero 
	
	// Reslice to remove the top element
	s.items = s.items[:index]
	return item, nil
}

// Pop removes and returns the bottom element of the stack.
// Returns an error if the stack is empty.
func (s *Stack[T]) PopFront() (T, error) {
	if s.IsEmpty() {
		var zero T // Returns the zero value of type T
		return zero, errors.New("stack is empty")
	}
	
	// Get the last item
	item := s.items[0]
	
	// Prevent memory leaks: erase the element reference before reslicing
	var zero T
	s.items[0] = zero 
	
	// Reslice to remove the top element
	s.items = s.items[1:]
	return item, nil
}

// Peek returns the top element without removing it.
func (s *Stack[T]) Peek() (T, error) {
	if s.IsEmpty() {
		var zero T
		return zero, errors.New("stack is empty")
	}
	return s.items[len(s.items)-1], nil
}

// IsEmpty checks if the stack has no elements.
func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

// Size returns the total number of items in the stack.
func (s *Stack[T]) Size() int {
	return len(s.items)
}

// Generate permutations of a sequence.
func Permutations(out chan []int, arr []int) {
    var helper func([]int, int)

    helper = func(arr []int, n int){
        if n == 1{
            tmp := make([]int, len(arr))
            copy(tmp, arr)
			out <- tmp
        } else {
            for i := 0; i < n; i++{
                helper(arr, n - 1)
                if n % 2 == 1{
                    tmp := arr[i]
                    arr[i] = arr[n - 1]
                    arr[n - 1] = tmp
                } else {
                    tmp := arr[0]
                    arr[0] = arr[n - 1]
                    arr[n - 1] = tmp
                }
            }
        }
    }
    helper(arr, len(arr))
	close(out)
}

// Generate permutations of a sequence.
func PermutationsArr(arr []int)[][]int{
	out := make(chan []int)
    res := [][]int{}
	for _ = range out {
		res = append(res, <-out)
	}
	return res
}

func Gotoxy(x, y int) {
	fmt.Printf( "\033[%d;%dH", x, y )
}

func Cls() {
    print( "\033[2J\033[0;0H" )
}
