#include <iostream>
#include <fstream>
#include <sstream>
#include <string>
#include <iterator>
#include <cstdint>
#include <cstring>
#include <cmath>
#include <vector>
#include <map>
#include <set>
#include <queue>
#include <algorithm>
#include <numeric>

#include "utils.h"

using namespace std;

const string test1[] = {"obbvb","roygbv","vbgyor","vvvvvv"};
const string test2[] = {"rybryb", "vrvbvg", "groovyyoyo", "roygbvroygbvroygbv"};

const string test[] = {
"#...#..\n"
".......\n"
"..#...#\n"
".......\n"
"#...#..\n"
".......\n"
"..#...#",

"..#....\n"
"....#..\n"
".#....#\n"
"...#...\n"
"#....#.\n"
"..#....\n"
"....#..",

"#######\n"
"#######\n"
"#######\n"
"#######\n"
"#######\n"
"#######\n"
"#######"};

#define DAY "day03"

bool DEBUG = false;
bool TEST = false;


int part1( const StringVector & data )
{
    int W = data[0].size();
    int H = data.size();
    int count = 0;
    for( int y = 0; y < H; y++ )
        for( int x = 0; x < W; x++ ) {
            if( data[y][x] != '#' )
                continue;
            for( int d = 1; d < min(W-x,H-y); d++ )
                if( data[y+d][x] == '#' && data[y][x+d] == '#' && data[y+d][x+d] == '#' )
                    count ++;
        }
    return count;
}

int part2( const StringVector & data )
{
    int W = data[0].size();
    int H = data.size();
    int count = 0;
    for( int y = 0; y < H; y++ )
        for( int x = 0; x < W; x++ ) {
            if( data[y][x] != '#' )
                continue;
            for( int dy = 0; dy < H-y; dy++ )
                for( int dx = 1; dx < W-x; dx++ )
                {
                    // 2,0:  +2,+1  -1,+2, +1,+3
                    // 4,1:  +1,+3  -3,+1  -1,+4
                    // 2,1:  +4,+2  -2,+4  +2,+6
                    int dx1 = x+dx;
                    int dy1 = y+dy;
                    int dx2 = x-dy;
                    int dy2 = y+dx;
                    int dx3 = x+dx-dy;
                    int dy3 = y+dx+dy;
                    if( between(0,dx2,W) && between(0,dy2,H) &&
                        between(0,dx3,W) && between(0,dy3,H) &&
                        data[dy1][dx1] == '#' && data[dy2][dx2] == '#' && data[dy3][dx3] == '#') 
                        count ++;
                }
        }
    return count;
}

int main( int argc, char ** argv )
{
    string name = *argv;
    while( *++argv )
    {
        string arg(*argv);
        if( arg == "debug")
            DEBUG = true;
        else if( arg =="test")
            TEST = true;
    }

    string input = TEST ? test1[0] : file_contents(DAY".txt");
    StringVector data = split(input);
    cout << "Part 1: " << part1(data) << "\n";
    cout << "Part 2: " << part2(data) << "\n";
}
