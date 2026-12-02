import os
import sys

day = os.path.splitext(os.path.basename(__file__))[0]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

"""roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"""
# This is a ring modulo 6.
test1 = ("obbvb","roygbv","vbgyor","vvvvvv")
test2 = ('rybryb', 'vrvbvg', 'groovyyoyo', 'roygbvroygbvroygbv')

if TEST:
    data = test1[0]
else:
    data = open(day+'.txt').read()

def translate(s):
    return ["roygbv".index(b) for b in s]

def compute(xl):
    pt = 0
    for i in xl:
        pos = pt % 6
        if i <= pos:
            pt += 6 - (pos - i)
        else:
            pt += i - pos
    return pt

def part1(data):
    xl = translate(data)
    return compute(xl)

def part2(data):
    xl = translate(data)
    # 0 1 2 3 4 5 should sort 0 5 4 3 2 1
    xl.sort( key=lambda k: (6-k) % 6)
    return compute(xl)
    
if TEST:
    for s in test1:
        print("Part 1:", part1(s))
    print()
    for s in test2:
        print("Part 2:", part2(s))
    print()

print("Part 1:", part1(data))
print("Part 2:", part2(data))
