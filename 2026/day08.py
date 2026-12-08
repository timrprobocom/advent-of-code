import os 
import sys
import math
import itertools

day = os.path.splitext(os.path.basename(__file__))[0][:5]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
Seed: abcde
Password start: 60
Password length: 8"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()
data = data.splitlines()

seed,start,length = [s.partition(": ")[2] for s in data]
start = int(start)-1
length = int(length)

# The repeat starting at 3 (length 4) makes is 5+1+2+3+4 long, or 5 + (N)(N+1)/2.

def repeats(seed,n):
    nsq = math.isqrt(n-len(seed))
    print(nsq*(nsq+1)//2)

# So, we figure out which repeat the character we want is in. 
# That's the same character as the reversed one in the previous repeat.
# We recursively go back to find the base letter.  One at a time.

def getNth(n):
    L = len(seed)
    if n < L:
        return seed[n]
    # Step s produces characters L + (s-1)*s//2 .. L + (s-1)*s//2 + s
    # which is formed from reversed(S[s-1:s+s-1]).
    # So each cycle through this reduces the length by sqrt.
    s = math.isqrt(n+n-L)-1

    # s is a tiny bit short of the target, so bump s until the repeat includes
    # our sequence.
    while not (L+(s-1)*s//2 <= n < L+s*(s+1)//2):
        s += 1
    assert L+(s-1)*s//2 <= n < L+s*(s+1)//2

    # What is the index within this repeat?
    idx = n-L-(s-1)*s//2

    # What is the matching index in the previous repeat (counting from the back)?
    new_idx = s+s-2-idx
    if DEBUG:
        print(f'{n=} {s=} {idx=} {new_idx=}')
    return getNth(new_idx)

def getall(offset):
    s = ''.join(getNth(start+offset+i) for i in range(length))
    return s

add = 100_000_000_000_000

print("Part 1:", getall(0))
print("Part 2:", getall(add))
