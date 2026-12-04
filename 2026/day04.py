import os
import sys

day = os.path.splitext(os.path.basename(__file__))[0]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???"""

test="""\
rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()
data = data.splitlines()

def onerow( row ):
    must = ''
    for clen in range(1,len(row)+1):
        fail = False
        must = ['?']*clen
        for i,c in enumerate(row):
            ix = i % clen
            if c != '?':
                if must[ix] == '?':
                    must[ix] = c
                elif must[ix] != c:
                    fail = True
                    break
        if not fail:
            break
    return ''.join(must).replace('?','r')

def part1(data):
    # Try each length in order.

    sum = 0
    for row in data:
        z = onerow(row)
        if DEBUG:
            print(z)
        sum += len(z)
    return sum

def part2(data):
    code = ''.join(data)
    return len(onerow(code))
    
print("Part 1:", part1(data))
print("Part 2:", part2(data))
