import os
import sys
import itertools

day = os.path.splitext(os.path.basename(__file__))[0][:5]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
[9] [*9] [/2] [1->9] [oct] [bksp]"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()
data = data.strip().split()

def execute( acc, btn ):
    btn = btn[1:-1]
    if btn == 'bksp':
        if len(acc) > 1:
            new = acc[:-1]
        else:
            new = '0'
    elif btn == 'oct':
        new = oct(int(acc))[2:]
    elif btn[0] == '*':
        new = str(int(acc) * int(btn[1:]))
    elif btn[0] == '/':
        new = str(int(acc) // int(btn[1:]))
    elif '->' in btn:
        a,_,b = btn.partition('->')
        new = acc.replace(a,b)
    else:
        if acc == '0':
            new = btn
        else:
            new = acc + btn
    return new if len(new) < 5 else acc

def cycle(acc, data):
    keep = set()
    for btn in data:
        res = execute(acc, btn)
        keep.add(res)
    return keep

# It only takes 11 cycles for my input, 15 for the test input.

def alldata(data, n=3):
    keep = set(['0'])
    last = set(['0'])
    for i in range(n):
        nxt = set()
        for val in last:
            nxt |= cycle( val, data )
        if len(nxt) == len(last):
            break
        last = nxt
        keep |= last
    return keep
            
def part1(data):
    many = alldata(data,3)
    return sum(int(i) for i in many)

def part2(data):
    many = alldata(data,100)
    return sum(int(i) for i in many)

#data = parse(data)
if DEBUG:
    print(data)

print("Part 1:", part1(data))
print("Part 2:", part2(data))
