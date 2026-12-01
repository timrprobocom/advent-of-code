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

const string test(
"57\n"
"57\n"
"55\n"
"57\n"
"76\n"
"78\n"
"57\n"
"45\n"
"43\n"
"78\n"
"43\n"
"76\n"
"43\n"
"78\n"
"57\n"
"45\n"
"57\n"
"76\n"
"43\n"
"43\n"
"76");


#define DAY "day01"

bool DEBUG = false;
bool TEST = false;

pair<int,int> part1 (IntVector & data )
{
    map<int,int> count;;
    for( auto & val : data )
        count[val] ++;

    vector<pair<int,int>> counts;
    for( auto & val : count )
        counts.push_back( make_pair(val.second, val.first) );

    sort( counts.begin(), counts.end() );

    int l = counts.size();
    int top = counts[l-3].second * counts[l-2].second * counts[l-1].second;
    int bot = counts[0].second * counts[1].second * counts[2].second;
    
    return make_pair(top,bot);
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
    istringstream iss(input);
    IntVector data;
    while( iss )
    {
        int i;
        iss >> i;
        data.push_back( i );
    }
    
    auto [p1, p2] = part1(data);
    cout << "Part 1: " << p1 << "\n";
    cout << "Part 2: " << p2 << "\n";
}
