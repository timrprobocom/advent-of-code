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
    "acc = acc + 48 if acc < 460\n"
    "acc = 1538 - acc\n"
    "acc = 2109 - acc if acc > 1055\n"
    "acc = acc + 513\n"
    "acc = acc + -8 if acc > 1554\n"
    "acc = 3937 - acc\n"
    "acc = 4773 - acc if acc > 2385\n"
    "acc = acc + 1 if acc > 2380\n"
    "acc = 4765 - acc if acc < 2382\n"
    "acc = acc + -1 if acc < 2384\n"
    "acc = 4769 - acc if acc < 2385\n"
    "acc = acc + -359";

#define DAY "day11"

bool DEBUG = false;
bool TEST = false;


int64_t run( const StringVector & code, long acc ) 
{
    for( auto & line : code )
    {
        StringVector words = split(line, " ");
        if( words.size() > 5 )
        {
            int64_t val = stol(words[8]);
            if( words[7] == ">" && acc <= val )
                continue;
            if( words[7] == "<" && acc >= val )
                continue;
        }

        if( words[3] == "+" )
            acc += stol(words[4]);
        else
            acc = stol(words[2]) - acc;
    }
    return acc;
}


int64_t part1( const StringVector & code )
{
    return run(code, 2026);
}


// For part 2, we have to run the program backwards to figure out
// the input ranges.
//
// Start with the range [2026,2026]
// The +/- commands tweak the range directly.

// This returns either 1 or 2 ranges.

vector<vector<int64_t>> backwards( const string & line, vector<int64_t> rng )
{
    auto words = split(line, " ");
    int64_t start = rng[0];
    int64_t end = rng[1];
    int64_t start2 = 0;
    int64_t end2 = 0;

    if( words[3] == "+" )
    {
        int64_t val = stol(words[4]);
        start2 = start - val;
        end2 = end - val;
    } 
    else 
    {
        int64_t val = stol(words[2]);
        start2 = val - end;
        end2 = val - start;
    }

    // For a non-conditional, we just return the modified range.

    vector<vector<int64_t>> output;

    if( words.size() > 5 )
    {
        // Conditional.  We end up with two ranges, based in the input
        // range (if false) and the computed range (if true).

        int64_t val = stol(words[8]);
        if( words[7] == "<" ) 
        {
            start = std::max(val, start);
            end2 = std::min(val-1, end2);
        }
        else if( words[7] == ">" ) 
        {
            end = std::min(val, end);
            start2 = std::max(val+1, start2);
        }

        if( start <= end )
        {
            output.push_back( {start, end} );
        }
    }

    if( start2 <= end2 )
    {
        output.push_back( {start2, end2} );
    }
    return output;
}

vector<vector<int64_t>> backwards_multiple( const string & line, vector<vector<int64_t>> ranges )
{
    // For each range in the ranges, run the instruction in reverse and track the results.

    vector<vector<int64_t>> out;
    for( auto rng : ranges )
    {
        auto next = backwards(line, rng);
        if( next.size() >= 1)
            out.push_back( next[0] );
        if( next.size() >= 2)
            out.push_back( next[1] );
    }

    sort(
        out.begin(), 
        out.end(),
        [](vector<int64_t> & a, vector<int64_t> & b) { return a[0] < b[0]; }
    );

    // Consolidate any overlapping ranges.

    vector<vector<int64_t>> output = { out.front() };
    out.erase( out.begin() );
    for( auto & rng : out )
    {
        if( rng[0] <= output.back()[1]+1 ) {
            output.back()[1] = max( output.back()[1], rng[1] );
        } else {
            output.push_back( rng );
        }
    }
    return output;
}

int64_t part2( StringVector & code )
{
    vector<vector<int64_t>> ranges = { { 2026, 2026 } };
    reverse(code.begin(), code.end());

    for( auto & line : code )
    {
        if( DEBUG )
            cout << line << "\n";

        ranges = backwards_multiple(line, ranges);

        if( DEBUG )
            cout << ranges.size() << "\n";
    }

    int64_t total = 0;
    for( auto & rng : ranges )
        total += rng[1] - rng[0] + 1;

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
    StringVector data = split(input, "\n");

    cout << "Part 1: " << part1(data) << "\n";
    cout << "Part 2: " << part2(data) << "\n";
}
