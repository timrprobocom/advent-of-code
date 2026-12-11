import os 
import sys
import math
import itertools
import heapq
from collections import defaultdict

day = os.path.splitext(os.path.basename(__file__))[0][:5]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()
data = data.splitlines()

def run( code, acc ):
    for line in code:
        words = line.split()
        if len(words) > 5:
            val = int(words[8])
            if words[7] == '>' and acc <= val:
                continue
            if words[7] == "<" and acc >= val:
                continue
        if words[2] == "acc":
            acc += int(words[4])
        else:
            acc = int(words[2]) - acc
    return acc

def part1(code):
    return run(code, 2026)

# For part 2, we have to run the program backwards to figure out
# the input ranges.
#
# Start with the range [2026,2026]
# The +/- commands tweak the range directly.

# This returns either 1 or 2 ranges.

def backwards( line, rng ):
    words = line.split()
    start, end = rng
    if words[3] == "+":
        val = int(words[4])
        start2 = start - int(words[4])
        end2 = end - int(words[4])
    else:
        val = int(words[2])
        start2 = int(words[2]) - end
        end2 = int(words[2]) - start

    # For a non-conditional, we just return the modified range.

    output = set()
    if len(words) > 5:
        # Conditional.  We end up with two ranges, based in the input
        # range (if false) and the computed range (if true)
        val = int(words[8])
        if words[7] == "<":
            start = max(val, start)
            end2 = min(val-1, end2)
        elif words[7] == ">":
            end = min(val, end)
            start2 = max(val+1, start2)

        if start <= end:
            output.add((start,end))

    if start2 <= end2:
        output.add((start2,end2))
    return output


def backwards_multiple( line, ranges ):

    # For each range in the ranges, run the instruction in reverse and track the results.

    out = set()
    for rng in ranges:
        out |= backwards(line, rng)
    ranges = sorted(out)

    # Consolidate any overlapping ranges.

    output = [list(ranges.pop(0))]
    for start,end in ranges:
        if start <= output[-1][1]+1:
            output[-1][1] = max(output[-1][1],end)
        else:
            output.append([start,end])
    return output

def part2(code):
    ranges = [(2026,2026)]
    for line in code[::-1]:
        if DEBUG:
            print(line)
        ranges = backwards_multiple(line, ranges)
        if DEBUG:
            print(len(ranges))

    if DEBUG:
        print(ranges)

    return sum(end-start+1 for start,end in ranges)

print("Part 1:", part1(data))
print("Part 2:", part2(data))
