import sys

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = "2 3 0 3 10 11 12 1 1 0 1 99 2 1 1 2"

if TEST:
    data = test
else:
    data = open('day08.txt').read()

data = list(int(k) for k in data.split())

# count of child nodes
# count of metadata
#   child nodes
# metadata

summeta = 0
def part1(data):
    global summeta
    nch = data.pop(0)
    nmd = data.pop(0)
    if DEBUG:
        print( nch, nmd )
    for i in range(nch):
        part1(data)
    for i in range(nmd):
        meta = data.pop(0)
        summeta += meta
    return summeta


def part2(data):
    nch = data.pop(0)
    nmd = data.pop(0)
    if DEBUG:
        print( nch, nmd )
    
    nodevals = list(part2(data) for i in range(nch))
    metadata = data[:nmd]
    for i in range(nmd):
        data.pop(0)

    if DEBUG:
        print( nch, nmd, 'nodevals', nodevals )
        print( nch, nmd, 'metadata', metadata )

    value = 0
    if nch:
        if DEBUG:
            print( nch, nmd, end='' )
        for i in metadata:
            if DEBUG:
                print( i, end='' )
            if i > 0 and i-1 < nch:
                value += nodevals[i-1]
    else:
        value = sum(metadata)

    if DEBUG:
        print( " == ", value )
    return value

print( "Part 1:", part1(data[:]))
print( "Part 2:", part2(data) )
