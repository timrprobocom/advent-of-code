import sys
import itertools

#
# Topological sort.
#

DEBUG = 'debug' in sys.argv
TEST = 'test' in sys.argv

test = (
'Step C must be finished before step A can begin.',
'Step C must be finished before step F can begin.',
'Step A must be finished before step B can begin.',
'Step A must be finished before step D can begin.',
'Step B must be finished before step E can begin.',
'Step D must be finished before step E can begin.',
'Step F must be finished before step E can begin.'
)

if TEST:
    data = test
    PENALTY = 0
    WORKERS = 2
else:
    data = open('day07.txt').readlines()
    PENALTY = 60
    WORKERS = 5

def pull(ln):
    parts = ln.split()
    return parts[1],parts[7]

data = [pull(t) for t in data]
if DEBUG:
    print(data)

class Node(object):
    def __init__(self, c):
        self.data = c
        self.next = []
        self.prev = []
    def __repr__(self):
        return  "(next=" + (','.join(self.next)) + ", prev=" + (','.join(self.prev)) + ")"

class Work(object):
    def __init__(self,c):
        self.code = c
        self.time = PENALTY + ord(c) - 64

def makegraph(data):
    vals = set()
    for i in data:
        vals.add( i[0] )
        vals.add( i[1] )

    graph = {}
    for v in vals:
        graph[v] = Node(v)

    for left,right in data:
        graph[left].next.append( right )
        graph[right].prev.append( left )

    return graph

ready = set()

# Remove a node from the nodes.

def eliminate(graph, c):
    for k,v in graph.items():
        if c in v.prev:
            v.prev.remove( c )

# Find the first ready node.

def findfirst(graph):
    rdy = list(ready)
    rdy.sort()
    for k in rdy:
        if not graph[k].prev:
            return k
    return None

# Move ready nodes to inprogress.

def StartWork(inprogress,graph):
    while len(inprogress) < WORKERS:
        nxt = findfirst(graph)
        if nxt:
            if DEBUG:
                print( "Starting ", nxt)
            ready.remove( nxt )
            inprogress.append( Work(nxt) )
        else:
            break

def part1(data):
    global ready
    graph = makegraph(data)

    # Find ready nodes.

    ready = set()
    for k,v in graph.items():
        if not v.prev:
            ready.add( k )

    answer = ''
    while ready:
        nxt = findfirst(graph)
        answer += nxt
        if DEBUG:
            print(nxt)
        ready = ready.union( set( graph[nxt].next ) )
        ready.remove( nxt )
        eliminate( graph, nxt )
    return answer

def part2(data):
    global ready
    graph = makegraph(data)

    # Find ready nodes.

    ready = set()
    for k,v in graph.items():
        if not v.prev:
            ready.add( k )

    inprogress = []
    StartWork(inprogress,graph)
    for i in itertools.count(1):
        if DEBUG:
            print( "Time", i)

# If there is still work to do, do it.

        if inprogress:
            still = []
            for n in inprogress:
                n.time -= 1
                if DEBUG:
                    print( n.code, n.time)
                if n.time:
                    still.append( n )
                else:
                    ready |= set( graph[n.code].next )
                    eliminate( graph, n.code )
            inprogress = still

        StartWork(inprogress,graph)
        if not ready and not inprogress:
            break
    return i

print("Part 1:", part1(data))
print("Part 2:", part2(data))
