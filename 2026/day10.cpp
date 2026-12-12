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
#include <complex>
#include <algorithm>
#include <numeric>

#include "utils.h"

using namespace std;

const string test = 
    "###################\n"
    "#@#...#@....#@....#\n"
    "#.#.#.#.###.#.#####\n"
    "#...#.#.#.#.#.#...#\n"
    "#.#####.#.#.#.#.#.#\n"
    "#....S#...#S#...#S#\n"
    "###################\n"
    "\n"
    "#########################\n"
    "#@..#.#@....#@..#.#@....#\n"
    "#.###.#.#####.#.#.#####.#\n"
    "#.....#.#...#.#.#.#.#...#\n"
    "#####.#.#.###.###.#.#.###\n"
    "#....S#....S#....S#....S#\n"
    "#########################\n"
    "\n"
    "#########################\n"
    "#@..#...#@....#.#@......#\n"
    "#.#.#.#.#.#####.#.#.#####\n"
    "#.#...#.#.#.....#.#.....#\n"
    "#.#######.#.###.#.#####.#\n"
    "#...#...#.#...#.#.#...#.#\n"
    "#.#.#.###.###.#.#.###.#.#\n"
    "#.#....S#.....#S#...#..S#\n"
    "#########################";

#define DAY "day10"

bool DEBUG = false;
bool TEST = false;

typedef Point<int> point_t;

point_t directions[4] = {point_t(0,1),point_t(1,0),point_t(0,-1),point_t(-1,0)};

// Convert the string into global information, include
// the list of bots, the set of targets, and the set of
// walls. 

struct grid_t {
    vector<point_t>  m_bots;
    vector<point_t>  m_tgts;
    set<point_t>  m_walls;
    map<point_t,long>   m_distance;

    bool is_wall( const point_t & pt )
    {
        return m_walls.find(pt) != m_walls.end();
    }

    void parse( const string & data )
    {
        vector<string> grid = split(data, "\n");
        for( int y = 0; y < grid.size(); y++ )
        {
            for( int x = 0; x < grid[y].size(); x++ )
            {
                char col = grid[y][x];
                point_t pt(x,y);
                if( col == '@' ) {
                    m_bots.push_back( pt );
                } else if( col == 'S' ) {
                    m_tgts.push_back( pt );
                } else if( col == '#' ) {
                    m_walls.insert( pt );
                }
            }
	}
    }

    // Compute distance from the shelter back to its bot.  We use this
    // with a priority queue to prioritize the final BFS.

    void compute_distances()
    {
        struct QueueItem {
            point_t     pt;
            int         length;
        };

        for( auto & tgt : m_tgts )
        {
            deque<QueueItem> queue;
            queue.push_back( QueueItem{tgt, 0} );
            m_distance[tgt] = 0;

            while( queue.size() ) 
            {
                QueueItem qi = queue.front();
                queue.pop_front();

                for( auto d : directions ) 
                {
                    point_t pt = qi.pt + d;
                    if( m_distance.find(pt) == m_distance.end() && !is_wall(pt) )
                    {
                        m_distance[pt] = qi.length+1;
                        queue.push_back( QueueItem{pt, qi.length+1} );
                    }
                }
            }
        }
    }

    long get_score( string & bots ) 
    {
        long maxx = 0;
        for( int i = 0; i < bots.size(); i += 2 ) 
        {
            maxx = max( maxx, m_distance[point_t(bots[i]-32,bots[i+1]-32) ] );
        }
        return maxx;
    }

    string step( string & bots, point_t d )
    {
        string newbot(bots);
        for( int i = 0; i < bots.size(); i += 2 )
        {
            int b1 = bots[i] - 32 + d.x;
            int b2 = bots[i+1] - 32 + d.y;
            if( !is_wall(point_t{b1,b2}) )
            {
                newbot[i] = b1 + 32;
                newbot[i+1] = b2 + 32;
            }
        }
        return newbot;
    }
};

typedef vector<grid_t>  Grids;

string makekey( const vector<point_t> & bots )
{
    string sb;
    for( auto pt : bots )
    {
        sb += pt.x + 32;
        sb += pt.y + 32;
    }
    return sb;
}

vector<point_t> getbots( const string & key )
{
    vector<point_t> pts;
    for( int i = 0; i < key.size(); i += 2 )
    {
        pts.push_back( point_t{key[i]-32, key[i+1]-32} );
    }
    return pts;
}

// This is a Dijkstra search, or an A* search.
// Now, the state is all three bot positions.

int bfsall( grid_t & grid )
{
    // This position's score is the largest distance remaining.

    struct QueueItem {
        long    prior;
        long    score;
        string  botkey;

        QueueItem( long p, long s, string b )
            : prior(p)
            , score(s)
            , botkey(b)
        {}

        bool operator< (const QueueItem & other) const
        {
            return prior > other.prior;
        }
    };

    auto tbots = makekey(grid.m_bots);

    map<string, int> dst;
    dst[tbots] = 0;

    map<string, long> fscore;
    fscore[tbots] = grid.get_score(tbots);

    priority_queue<QueueItem> dijk_q;
    dijk_q.emplace( fscore[tbots], fscore[tbots], tbots );

    while( !dijk_q.empty() )
    {
        auto qi = dijk_q.top();
        dijk_q.pop();

        // If this is not better than the best path so far, skip it.
        if( qi.prior > fscore[qi.botkey] )
            continue;

        // If all bots are at distance zero, winner.
        if( qi.score == 0 ) {
            return qi.prior;
        }

        for( auto & d : directions )
        {
            string nextkey = grid.step( qi.botkey, d );
            auto nextdist = dst.find(nextkey);
            if( nextdist == dst.end() || nextdist->second > dst[qi.botkey] + 1 )
            {
                // Distance we have come.
                dst[nextkey] = dst[qi.botkey] + 1;
                // Distance we have to go.
                auto cur_score = grid.get_score(nextkey);
                fscore[nextkey] = dst[nextkey] + cur_score;
                dijk_q.emplace( fscore[nextkey], cur_score, nextkey );
            }
        }
    }

    return -1;
}

long part1( Grids & grids )
{
    long total = 1;
    for( auto & grid : grids )
    {
        int sum = 0;
        for( auto & bot : grid.m_bots )
            sum += grid.m_distance[bot];
        total *= sum;
    }
    return total;
}

long part2( Grids & grids )
{
    long total = 1;
    for( auto & grid : grids )
    {
        auto t = bfsall( grid );
        if( DEBUG )
            cout << "--- " << t << "\n";
        total *= t;
    }
    return total;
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
    StringVector data = split(input, "\n\n");
    Grids grids(data.size());
    for( int i = 0; i < data.size(); i++ )
    {
        grids[i].parse(data[i]);
        grids[i].compute_distances();
    }

    cout << "Part 1: " << part1(grids) << "\n";
    cout << "Part 2: " << part2(grids) << "\n";
}

