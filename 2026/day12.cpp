#include <iostream>
#include <fstream>
#include <sstream>
#include <string>
#include <cstdint>
#include <cstring>
#include <climits>
#include <vector>
#include <map>
#include <set>
#include <queue>
#include <algorithm>

#include "utils.h"

using namespace std;

#define DAY "day12"

bool DEBUG = false;
bool TEST = false;

typedef Point<int> point_t;

map<char,point_t> directions{
    {'n', {0, -1}},
    {'e', {1, 0}},
    {'s', {0, 1}},
    {'w', {-1, 0}},
};

map<char,char> across{
    {'n', 's'},
    {'e', 'w'},
    {'s', 'n'},
    {'w', 'e'}
};

struct Grid {
    char        name;
    StringVector recur;
    StringVector maze;
};

// Convert the input into a set of structures.

vector<Grid> parse( const string & data )
{
    vector<Grid> grids;
    for( auto section : split(data, "\n\n\n") ) 
    {
        Grid grid;
        StringVector chunks = split(section, "\n\n");
        grids.push_back({
            chunks[0][6],
            split(chunks[1], "\n"),
            split(chunks[2], "\n")
        });
    }

    return grids;
}

struct position_t {
    point_t     pt;
    char        side;

    bool operator== (const position_t & other) const
    {
        int p1 = (pt.x << 16) | (pt.y << 8) | side;
        int p2 = (other.pt.x << 16) | (other.pt.y << 8) | other.side;
        return p1 == p2;
    }

    bool operator< (const position_t & other) const
    {
        int p1 = (pt.x << 16) | (pt.y << 8) | side;
        int p2 = (other.pt.x << 16) | (other.pt.y << 8) | other.side;
        return p1 < p2;
    }
};

typedef map<char,map<string,long>> links_t;

// Find the shortest distance from the start point to each exit door.

map<position_t,long> 
shortest_paths( const StringVector & tmplt, links_t & links, vector<position_t> & starts )
{
    struct QueueItem {
        long            prior;
        position_t      pos;

        QueueItem( long p, position_t s )
            : prior(p)
            , pos(s)
        { }

        bool operator< (const QueueItem & other) const
        {
            return prior > other.prior;
        }
    };

    int width = tmplt.size();

    priority_queue<QueueItem> queue;
    for( auto & s : starts )
        queue.emplace(0, s);

    map<position_t,long> best;
    while( !queue.empty() )
    {
        auto qi = queue.top();
        queue.pop();

        auto ptfrom = qi.pos;
        auto cost = qi.prior;

        if( best.find(ptfrom) != best.end() )
            continue;

        best[ptfrom] = cost;
        for( auto kv : links[tmplt[ptfrom.pt.y][ptfrom.pt.x]] )
        {
            if( kv.first[0] == ptfrom.side )
            {
                queue.emplace( cost+kv.second, position_t{ptfrom.pt,kv.first[1]} );
            }
        }

        point_t next = ptfrom.pt + directions[ptfrom.side];
        if( between(0, next.x, width) && between(0, next.y, width) )
        {
            queue.emplace( cost+1, position_t{next, across[ptfrom.side]} );
        }
    }
    return best;
}


// Find the minimum distance between all door pairs of each mini maze.

map<string,long>
door_to_door( StringVector & maze ) 
{
    int width = maze.size();
    string col0;
    string coln;
    for( auto & row : maze )
    {
        col0 += row.front();
        coln += row.back();
    }

    map<char,point_t> doors = {
        {'n', {int(maze.front().find('.')), 0}},
        {'s', {int(maze.back().find('.')),  width - 1}},
        {'w', {0, int(col0.find('.'))}}, 
        {'e', {width - 1, int(coln.find('.'))}}
    };

    map<string,long> links;
    for( auto & kv : doors )
    {
        auto sname = kv.first;
        auto start = kv.second;

        map<point_t,int> distances;
        distances[start] = 0;

        deque<point_t> queue;
        queue.push_back( start );

        while( !queue.empty() )
        {
            auto pt = queue.front();
            queue.pop_front();
            for( auto & kv : directions )
            {
                auto dxy = pt + kv.second;
                if( !between(0, dxy.x, width) || !between(0, dxy.y, width) )
                    continue;

                if( maze[dxy.y][dxy.x] == '.' && distances.find(dxy) == distances.end() )
                {
                    distances[dxy] = distances[pt] + 1;
                    queue.push_back(dxy);
                }
            }
        }

        for( auto & kv : doors )
        {
            auto ename = kv.first;
            auto end = kv.second;
            char name[] = {sname,ename};

            if( sname != ename && distances.find(end) != distances.end() )
                links[string(name,2)] = distances[end];
        }
    }
    return links;
}


void show_links( links_t & links ) 
{
    cout << "links:\n";
    for( auto & kv : links )
    {
        cout << kv.first << ":\n";
        for( auto & kv2 : kv.second )
        {
            cout << "  " << kv2.first << ": " << kv2.second << "\n";
        }
    }
}

// Find the weighted best path from the middle of each edge to the
// middle of each other edge.  Basically the same as door_to_door
// except we treat every block as a unit.

map<string,long>
phase_to_phase( const StringVector & tmplt, links_t & links )
{
    int last = tmplt.size() - 1;
    int middle = last / 2;
    vector<position_t> doors = {
        {point_t{middle, 0}, 'n'},
	{point_t{last, middle}, 'e'},
	{point_t{middle, last}, 's'},
	{point_t{0, middle}, 'w'},
    };

    map<string,long> result;
    for( auto & start : doors )
    {
        auto sname = start.side;
        vector<position_t> starts { start };
        auto best = shortest_paths( tmplt, links, starts );
        for( auto & kv : best )
        {
        }
        for( auto & end : doors )
        {
            auto ename = end.side;
            if( sname != ename && best.find(end) != best.end() ) 
            {
                char name[] = {sname,ename};
                result[string(name,2)] = best[end];
            }
        }
    }
    return result;
}

long part1( vector<Grid> & grids )
{
    links_t links;
    for( auto & grid : grids )
    {
        links[grid.name] = door_to_door(grid.maze);
    }

    if( DEBUG ) {
        show_links( links );
    }

    for( int range = 0; range < 8; range ++ )
    {
        links_t link2;
        for( auto & grid : grids )
        {
            link2[grid.name] = phase_to_phase( grid.recur, links);
        }

        links.swap( link2 );
        if( DEBUG )
            show_links( links );
    }

    // That has built all the links.

    StringVector workshop;
    for( auto & grid : grids )
        if( grid.name == 'T' )
            workshop = grid.recur;

    int last = workshop.size() - 1;
    vector<position_t> starts;
    for( int y = 0; y < workshop.size(); y++ )
    {
        starts.push_back( position_t{point_t{0,y}, 'w'} );
    }
    auto best = shortest_paths(workshop, links, starts);

    long out = LONG_MAX;
    for( auto & kv : best )
    {
        auto end = kv.first;
        long cost = kv.second;

        if( end.pt.x == last && end.side == 'e' ) {
            out = std::min(cost, out);
        }
    }

    return out;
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

    string input = TEST ? file_contents(DAY"test.txt") : file_contents(DAY".txt");
    vector<Grid> grids = parse(input);

    cout << "Part 1: " << part1(grids) << "\n";
}
