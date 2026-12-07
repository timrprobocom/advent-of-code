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

const string test = 
    "7-8\n"
    "6-9,8\n"
    "1-4,6\n"
    "5-7,6,2\n"
    "9-2,4\n"
    "3-1\n"
    "8-3";

#define DAY "day06"

bool DEBUG = false;
bool TEST = false;

typedef set<string> StringSet;
typedef vector<vector<int>> IntIntVector;

IntIntVector parse( const string & data )
{
    IntIntVector nums(1);
    int accum = 0;
    for( auto c : data )
        switch( c )
        {
            case '-':
            case ',':
                nums.back().push_back(accum);
                accum = 0;
                break;
            case '\n':
                nums.back().push_back(accum);
                accum = 0;
                nums.resize( nums.size()+1 );
                break;
            case '0': case '1': case '2': case '3': case '4':
            case '5': case '6': case '7': case '8': case '9':
                accum = accum * 10 + c - '0';
                break;
        }
    nums.back().push_back(accum);
    return nums;
}

bool contains( const vector<int> & vec, int val )
{
    return find( vec.begin(), vec.end(), val ) != vec.end();
}

int SIZE = 0;

IntIntVector buildgrid( const IntIntVector & data ) 
{
    // Map out the connections..
    
    map<int,vector<int>> connx;
    for( auto v : data )
    {
        int a = v[0];
        for( int i = 1; i < v.size(); i++ )
        {
            int b = v[i];
            connx[a].push_back(b);
            connx[b].push_back(a);
        }
    }
    if( DEBUG )
    {
        cout << "Connx:\n";
        for( auto kv : connx ) {
            cout << kv.first << ":";
            for( auto kvi : kv.second )
                cout << " " << kvi;
            cout << "\n";
        }
    }

    SIZE = isqrt(connx.size());

    // How many in each connection set?

    map<int,vector<int>> lengths;
    for( auto kv : connx )
        lengths[kv.second.size()].push_back(kv.first);

    if( DEBUG ) 
    {
        cout << "Lengths:\n";
        for( auto kv : lengths ) {
            cout << kv.first << ":";
            for( auto kvi : kv.second )
                cout << " " << kvi;
            cout << "\n";
        }
    }
    
    // Construct a grid.

    IntIntVector grid(SIZE);
    for( int i = 0; i < SIZE; i++ )
        grid[i].resize(SIZE);

    // OK, do the top row.  Pick one of the 2's at random.

    grid[0][0] = lengths[2].front();
    lengths[2].erase(lengths[2].begin());

    // Fill in the rest of the top row with 3s.

    for( int x = 1; x < SIZE-1; x++ )
    {
        for( int i = 0; i < lengths[3].size(); i++ )
        {
            int v = lengths[3][i];
            if( contains( connx[grid[x-1][0]], v ))
            {
                grid[x][0] = v;
                lengths[3].erase( lengths[3].begin() + i );
                break;
            }
        }
    }

    // Fill in the top right corner.

    for( int i = 0; i < lengths[2].size(); i++ )
    {
        int v = lengths[2][i];
        if( contains( connx[grid[SIZE-2][0]], v ))
        {
            grid[SIZE-1][0] = v;
            lengths[2].erase( lengths[2].begin() + i );
            break;
        }
    }

    // Do the rest of the rows.

    for( int y = 1; y < SIZE-1; y++ )
    {
        for( int i = 0; i < lengths[3].size(); i++ )
        {
            int v = lengths[3][i];
            if( contains( connx[grid[0][y-1]], v ))
            {
                grid[0][y] = v;
                lengths[3].erase( lengths[3].begin() + i );
                break;
            }
        }

        for( int x = 1; x < SIZE-1; x++ )
        {
            for( int i = 0; i < lengths[4].size(); i++ )
            {
                int v = lengths[4][i];
                if( contains( connx[grid[x][y-1]], v ))
                {
                    grid[x][y] = v;
                    lengths[4].erase( lengths[4].begin() + i );
                    break;
                }
            }
        }

        for( int i = 0; i < lengths[3].size(); i++ )
        {
            int v = lengths[3][i];
            if( contains( connx[grid[SIZE-1][y-1]], v ))
            {
                grid[SIZE-1][y] = v;
                lengths[3].erase( lengths[3].begin() + i );
                break;
            }
        }
    }

    // We don't even finish the bottom row.

    return grid;
}

int part1( const IntIntVector & grid )
{
    return grid[SIZE/2][SIZE/2];
}

// Part two is harder.
//
// There are 8 possible flips/rotations.  Aren't there?

// We need one where delta from [1] to [2] is -22, +21

// Flip top to bot is x->x y->size-y-1
// Flip L ro T is x->size-x-1  y->y
// Rotate 90 CW is x-> size-y-1  y->x

typedef Point<int> point_t;

typedef map<int, point_t> PointMap;

void flip_h( PointMap & points ) 
{
    for( auto && kv : points )
    {
        kv.second = point_t(SIZE-kv.second.x-1, kv.second.y );
    }
}

void flip_v( PointMap & points ) 
{
    for( auto && kv : points )
    {
        kv.second = point_t(kv.second.x, SIZE-kv.second.y-1);
    }
}

void rot_cw( PointMap & points ) 
{
    for( auto && kv : points )
    {
        kv.second = point_t(SIZE-kv.second.y-1, kv.second.x);
    }
}

const point_t TARGET1 (47,30);
const point_t TARGET2 (29,59);
const point_t TARGET3 (56,35);

bool check(  PointMap & points )
{
    auto p1 = points[1];
    auto p2 = points[2];
    auto p3 = points[3];
    auto tgt12 = TARGET2 - TARGET1;
    auto tgt13 = TARGET3 - TARGET1;
    return p2-p1 == tgt12 && p3-p1 == tgt13;
}

point_t part2( const IntIntVector & grid )
{
    PointMap points;
    for( int y = 0; y < SIZE; y++ )
        for( int x = 0; x < SIZE; x++ )
            points[grid[y][x]] = point_t(x,y);

    // The light with ID 1 goes at coordinates 47,30.
    // The light with ID 2 goes at coordinates 29,59.
    // The light with ID 3 goes at coordinates 56,35.

    if( DEBUG ) 
    {
        cout << "1: " << points[1].x << "," << points[1].y << "\n";
        cout << "2: " << points[2].x << "," << points[2].y << "\n";
        cout << "3: " << points[3].x << "," << points[3].y << "\n";
        cout << "2026: " << points[2026].x << "," << points[2026].y << "\n";
    }

    if( !check(points) )
    {
        for( int xlate = 0; xlate < 7; xlate++ )
        {
            if( xlate == 3 )
                flip_h(points);
            else
                rot_cw(points);

            if( DEBUG ) 
            {
                cout << "1: " << points[1].x << "," << points[1].y << "\n";
                cout << "2: " << points[2].x << "," << points[2].y << "\n";
                cout << "3: " << points[3].x << "," << points[3].y << "\n";
                cout << "2026: " << points[2026].x << "," << points[2026].y << "\n";
            }

            if( check(points) ) {
                break;
            }
        }
    }
    return points[2026] - points[1] + TARGET1;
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

    string input = TEST ? test : file_contents(DAY".txt");
    IntIntVector data = buildgrid(parse(input));
    cout << "Part 1: " << part1(data) << "\n";
    if( !TEST )
    {
        point_t p2 = part2(data);
        cout << "Part 2: (" << p2.x << ", " << p2.y << ")\n";
    }
}

