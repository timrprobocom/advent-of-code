import sys
from pprint import pprint
from intcode import Program

DEBUG = False

# This has an awful lot of manual pre-processing.

class Cell:
    door = 0
    bad = False
    def __init__(self, name=""):
        self.name = name
        self.doors = []
        self.items = []
        self.goto = {}

    def __repr__(self):
        return f"<Cell {self.name}: {self.doors}, {self.items} via {self.goto}>" 

## Our map:
#{'Arcade': <Cell : ['north', 'west'], ['sand'] via {'north': 'Security Checkpoint', 'west': 'Engineering'}>,
# 'Corridor': <Cell : ['north', 'west', 'south'], ['escape pod'] via {'north': 'Gift Wrapping Center', 'west': 'Passages', 'south': 'Hot Chocolate Fountain'}>,
# 'Crew Quarters': <Cell : ['north'], [] via {'north': 'Hot Chocolate Fountain'}>,
# 'Engineering': <Cell : ['east', 'west'], ['semiconductor'] via {'east': 'Arcade', 'west': 'Science Lab'}>,
# 'Gift Wrapping Center': <Cell : ['south'], ['hypercube'] via {'south': 'Corridor'}>,
# 'Hallway': <Cell : ['east', 'west'], [] via {'east': 'Holodeck', 'west': 'Sick Bay'}>,
# 'Holodeck': <Cell : ['west'], ['planetoid'] via {'west': 'Hallway'}>,
# 'Hot Chocolate Fountain': <Cell : ['north', 'south', 'west'], ['spool of cat6'] via {'north': 'Corridor', 'south': 'Crew Quarters', 'west': 'Hull Breach'}>,
# 'Hull Breach': <Cell : ['north', 'east', 'south'], [] via {'north': 'Kitchen', 'east': 'Hot Chocolate Fountain', 'south': 'Storage'}>,
# 'Kitchen': <Cell : ['north', 'west', 'south'], ['festive hat'] via {'north': 'Warp Drive Maintenance', 'west': 'Observatory', 'south': 'Hull Breach'}>,
# 'Navigation': <Cell : ['west'], ['space heater'] via {'west': 'Storage'}>,
# 'Observatory': <Cell : ['north', 'east'], ['dark matter'] via {'north': 'Science Lab', 'east': 'Kitchen'}>,
# 'Passages': <Cell : ['east'], [] via {'east': 'Corridor'}>,
# 'Pressure-Sensitive Floor': <Cell : ['south', 'west', 'east'], [] via {'south': 'Arcade'}>,
# 'Science Lab': <Cell : ['east', 'south'], ['photons'] via {'east': 'Engineering', 'south': 'Observatory'}>,
# 'Security Checkpoint': <Cell : ['west', 'south'], [] via {'west': 'Pressure-Sensitive Floor'}>,
# 'Sick Bay': <Cell : ['east', 'north'], ['giant electromagnet'] via {'east': 'Hallway', 'north': 'Stables'}>,
# 'Stables': <Cell : ['south', 'north'], [] via {'south': 'Sick Bay', 'north': 'Storage'}>,
# 'Storage': <Cell : ['east', 'south', 'north'], ['infinite loop'] via {'east': 'Navigation', 'south': 'Stables', 'north': 'Hull Breach'}>,
# 'Warp Drive Maintenance': <Cell : ['south'], ['molten lava'] via {'south': 'Kitchen'}>}

## List of items:
#['festive hat',
# 'molten lava', -- fatal
# 'dark matter', -- too heavy by itself
# 'photons',    -- fatal
# 'semiconductor',
# 'sand',
# 'spool of cat6', -- too heavy by itself
# 'escape pod',  -- fatal
# 'hypercube',
# 'infinite loop', -- fatal
# 'space heater',
# 'giant electromagnet', -- fatal
# 'planetoid']

# We need to collect some of the items, and not touch others,
# before going to the security checkpoint.

# This is the winning combo.
needs = ['festive hat', 'hypercube', 'semiconductor', 'space heater']

opposite = {
    "north": "south",
    "west": "east",
    "south": "north",
    "east": "west"
}

def order(doors,indoor):
    opp = opposite[indoor]
    doors.remove(opp)
    doors.append(opp)
    return doors

# Every input ends with "Command?\n".

class Prog25(Program):
    def __init__(self,pgm):
        Program.__init__(self,pgm)
        self.string = []
        self.remember = ""
        self.position = ""
        self.grid = {}
        self.moves = []
        self.items = []
        self.path_to_exit = []
        self.exiting = False

        self.read_input = self.move_input

    def manual_input(self):
        if not self.string:
            answer = input()
            self.queue(answer)
        return int(self.string.pop(0))

    def learn_input(self):
        if not self.string:
            print("Reached the end")
            pprint(self.grid)
            print("Items:")
            pprint(self.items)
            exit(0)
        return int(self.string.pop(0))

    def move_input(self):
        if not self.string:
            if self.exiting:
                print("ABORTING")
                exit(0)
            # We reach here at the end of the gathering phase.
            # Now we head straight to the exit.
            if DEBUG:
                print("Moving to exit!")
                print(self.path_to_exit)
            self.exiting = True
            for move in self.path_to_exit:
                self.queue(move)
        return int(self.string.pop(0))

    def queue(self,intake):
        self.string.extend(list(ord(s) for s in intake+'\n'))
         
    def send_output(self,x):
        self.remember += chr(x)
        if self.remember[-3:] == "d?\n":
            self.gather(self.remember)
            self.remember= ""

    def gather(self,cmd):
        if DEBUG:
            print(self.remember)
        if 'You take' in self.remember or self.exiting:
            return
        if self.read_input == self.manual_input:
            return
        lines = [l for l in self.remember.splitlines() if l]
        name = lines[0][3:-3]
        self.position = name
        if self.moves:
            how,who = self.gothere
            self.grid[who].goto[how] = name
        if name.startswith("Pressure"):
            if self.path_to_exit:
                print("ABORTING")
                exit()
            self.path_to_exit = self.moves[:]
        if name not in self.grid:
            cell = Cell()
            which = cell.doors
            for line in lines:
                if line.startswith("Items"):
                    which = cell.items
                elif line and line[0] == '-':
                    which.append( line[2:] )
                    if which == cell.items:
                        self.items.append( line[2:] )
            if self.moves:
                cell.doors = order( cell.doors, self.moves[-1] )
            for item in cell.items:
                if item in needs:
                    if DEBUG:
                        print("Taking",item)
                    self.queue('take '+item)
                    needs.remove(item)
            self.grid[name] = cell
            if DEBUG:
                pprint(self.grid)
        else:
            cell = self.grid[name]

        if cell.door < len(cell.doors):
            go = cell.doors[cell.door]
            cell.door += 1
            self.gothere = (go,name)
            self.moves.append( go )
            self.queue(go)
            if DEBUG:
                print("Moving",go,"from",name)
                print(self.moves)
            

real = list(eval(open('day25.txt').read()))
pgm = Prog25(real)
DEBUG = pgm.read_input != pgm.move_input
pgm.run()

if DEBUG:
    print(pgm.remember)
s = [c for c in pgm.remember if c.isdigit()]
print("Part 1:", ''.join(s))
