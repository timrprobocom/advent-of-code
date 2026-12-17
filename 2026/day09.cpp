#include <iostream>
#include <fstream>
#include <sstream>
#include <string>
#include <cstdint>
#include <cstring>
#include <cmath>
#include <vector>
#include <map>
#include <set>
#include <queue>
#include <algorithm>

#include "utils.h"

using namespace std;

const string test = 
    "..........\n"
    ".|.F..|...\n"
    "..|....-..\n"
    "...L.F-..J\n"
    "L...#...-.\n"
    ".....-...|\n"
    "..7#L..|..\n"
    "|.........\n"
    "..||..-.-.\n"
    "..........";

#define DAY "day09"

bool DEBUG = false;
bool TEST = false;

typedef Point<int> point_t;
int WIDTH;
int HEIGHT;

typedef vector<vector<char>> Grid;

map<char,int> cost = {
    {'|', 2},
    {'-', 3},
    {'F', 5},
    {'7', 7},
    {'L', 11},
    {'J', 13}
};

long timecost( const Grid & data )
{
    long total = 0;
    for( int y = 0; y < HEIGHT; y++ )
        for( int x = 0; x < WIDTH; x++ )
            total += (y + 1 + x * 1000) * cost[data[y][x]];
    return total;
}

// There are only four directions to consider.

// This is the same as my "feeds" variables, but smarter.

struct Neighbor {
    char        direc;
    point_t     delta;
    string      feeds;
};

Neighbor neighbors[] = {
    {'T', point_t{ 0,-1}, "|F7"},
    {'B', point_t{ 0, 1}, "|LJ"},
    {'L', point_t{-1, 0}, "-FL"},
    {'R', point_t{ 1, 0}, "-J7"},
};

map<string,char> shapes = {
    {"TB", '|'},
    {"LR", '-'},
    {"TL", 'J'},
    {"TR", 'L'},
    {"BR", 'F'},
    {"BL", '7'},
};


point_t directions[4] = {point_t(0,1),point_t(1,0),point_t(0,-1),point_t(-1,0)};

map<char,array<point_t,2>> pipes = {
    {'|', {point_t{0, -1}, point_t{0, 1}}},
    {'-', {point_t{-1, 0}, point_t{1, 0}}},
    {'F', {point_t{0, 1}, point_t{1, 0}}},
    {'7', {point_t{0, 1}, point_t{-1, 0}}},
    {'L', {point_t{0, -1}, point_t{1, 0}}},
    {'J', {point_t{0, -1}, point_t{-1, 0}}},
};

void printgrid( Grid grid ) {
    cout << "\n";
    for( auto row : grid )
        cout << string(row.begin(), row.end()) << endl;
}

long part1( Grid & grid )
{
    if( DEBUG )
        printgrid(grid);

    // Construct a list of empty spots.

    vector<point_t> possible;
    for( int y = 0; y < HEIGHT; y++ )
        for( int x = 0; x < WIDTH; x++ )
            if( grid[y][x] == '.' ) 
                possible.push_back( point_t(x,y) );

    for(;;) 
    {
        vector<point_t> nextpos;

        // For each open cell.

        for( auto & pt : possible )
        {
            string required;
            string blocked;

            // Count up the feeds and blocks.

            for( auto & neighbor : neighbors )
            {
                point_t dxy = pt + neighbor.delta;
                char c = '#';
                if( between(0, dxy.x, WIDTH) && between(0, dxy.y, HEIGHT) )
                    c = grid[dxy.y][dxy.x];

                if( neighbor.feeds.find(c) != string::npos )
                    required += neighbor.direc;
                else if( c != '.' )
                    blocked += neighbor.direc;
            }

            // If there are exactly two feeds in, connect them.
            // If there are exactly two blocks, connect the other two.
            // Otherwise, leave it for next time.

            if( required.size() == 2 )
            {
                grid[pt.y][pt.x] = shapes[required];
            }
            else if( blocked.size() == 2 )
            {
                string nxt;
                for( auto & neighbor : neighbors )
                    if( blocked.find(neighbor.direc) == string::npos )
                        nxt += neighbor.direc;

                grid[pt.y][pt.x] = shapes[nxt];
            } 
            else {
                nextpos.push_back( pt );
            }
        }

        if( nextpos.size() == possible.size() )
            // There are no more.
            break;

        possible = nextpos;
    }

    if( DEBUG )
        printgrid(grid);

    return timecost(grid);
}


template<typename T, typename U>
void remove( vector<T> & vec, const U & thg ) {
    auto it = find( vec.begin(), vec.end(), thg );
    if( it != vec.end() )
        vec.erase( it );
};

struct state_t {
    set<point_t>        m_cells;
    int                 n;
    map<point_t,vector<point_t>>        m_allowed;
    map<point_t,set<point_t>> m_forced;
    map<point_t,point_t> m_end;
    map<point_t,int>    m_size;
    deque<point_t>      m_todo;
    
    void findUnblocked( Grid grid )
    {
        // Find all the unblocked cells.

        for( int y = 0; y < HEIGHT; y++ )
            for( int x = 0; x < WIDTH; x++ )
                if( grid[y][x] != '#' )
                    m_cells.insert(point_t(x,y));

        // Total number of cells to fix.

        n = m_cells.size();
    }

    void enumerateNeighbors( )
    {
        for( auto & pt : m_cells )
        {
            m_allowed[pt].reserve(4);
            for( auto & delta : directions )
            {
                point_t dxy = pt + delta;
                if( contains(m_cells, dxy) )
                    m_allowed[pt].push_back( dxy );
            }
        }

        // Enumerate the required connections for each cell.
        // Each path tracks its opposite endpoint and length.
        // Initially, every tile is a path of length one.

        for( auto & pt : m_cells ) 
        {
            m_end[pt] = pt;
            m_size[pt] = 1;
        }
    }

    // Forbid a connection from p to q.

    void forbid( point_t  p, point_t q )
    {
        if( contains( m_allowed[q], p ) )
        {
            remove( m_allowed[p], q );
            remove( m_allowed[q], p );
            m_todo.push_back(p);
            m_todo.push_back(q);
        }
    }

    // Force a connection between p and q.

    void force( point_t p, point_t q )
    {
        if( contains(m_forced[p], q) )
            return;

        auto a = m_end[p];
        auto b = m_end[q];

        if( a != q ) 
        {
            // Merge the two paths.
            auto s = m_size[p] + m_size[q];
            m_end[a] = b;
            m_end[b] = a;
            m_size[a] = s;
            m_size[b] = s;
        }

        m_forced[p].insert( q );
        m_forced[q].insert( p );

        m_todo.push_back( p );
        m_todo.push_back( q );

        if( a != q && m_size[a] < n )
            if( contains(m_allowed[a], b) && !contains(m_forced[a], b) )
                forbid(a, b);
    }
};

long part2( Grid & grid )
{
    // Find all the unblocked cells.

    state_t state;
    state.findUnblocked(grid);

    // Enumerate the open cells surrounding each cell.

    state.enumerateNeighbors();

    // Enumerate the required connections for each cell.
    // Each path tracks its opposite endpoint and length.
    // Initially, every tile is a path of length one.

    state.m_todo.assign( state.m_cells.begin(), state.m_cells.end() );

    // Do one run through of the grid.  One is enough.

    for( auto & p : state.m_cells )
    {
        // If a cell is connecting two neighbors, force the connection.

        auto sides = pipes.find(grid[p.y][p.x]);
        if( sides != pipes.end() )
        {
            point_t p1 = p + sides->second[0];
            point_t p2 = p + sides->second[1];
            state.force(p, p1);
            state.force(p, p2);

            for( auto & q : state.m_allowed[p] )
                if( q != p1 && q != p2 )
                    state.forbid( p, q );
        }
    }

    while( !state.m_todo.empty() )
    {
        auto p = state.m_todo.front();
        state.m_todo.pop_front();

        if( state.m_forced[p].size() == 2 )
        {
            for( const point_t & q : state.m_allowed[p] )
                if( !contains(state.m_forced[p], q) )
                    state.forbid(p, q);
        }
        else if( state.m_allowed[p].size() == 2 )
        {
            for( const point_t & q : state.m_allowed[p] )
                if( !contains(state.m_forced[p], q) )
                    state.force(p, q);
        }
    }

    // Map deltas to characters.
    //
    // Convert the forced connections from deltas back into trace characters.

    for( auto & pt : state.m_cells )
    {
        if( state.m_forced[pt].size() == 2 )
        {
            vector<point_t> dq( state.m_forced[pt].begin(), state.m_forced[pt].end() );
            auto dq1 = dq[0] - pt;
            auto dq2 = dq[1] - pt;
            for( auto & ppp : pipes )
            {
                if( (ppp.second[0] == dq1 && ppp.second[1] == dq2) 
                    ||
                    (ppp.second[0] == dq2 && ppp.second[1] == dq1) )
                {
                    grid[pt.y][pt.x] = ppp.first;
                    break;
                }
            }
        }
    }
    if( DEBUG ) 
        printgrid(grid);

    return timecost(grid);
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
    StringVector data = split(input, "\n");
    WIDTH = data[0].size();
    HEIGHT = data.size();

    Grid grid(HEIGHT);
    for( int i = 0; i < HEIGHT; i++ )
        grid[i] = vector<char>(data[i].begin(), data[i].end());
        
    cout << "Part 1: " << part1(grid) << "\n";
    cout << "Part 2: " << part2(grid) << "\n";
}
