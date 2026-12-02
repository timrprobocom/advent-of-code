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

// """roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"""
// This is a ring modulo 6.
const string test1[] = {"obbvb","roygbv","vbgyor","vvvvvv"};
const string test2[] = {"rybryb", "vrvbvg", "groovyyoyo", "roygbvroygbvroygbv"};

#define DAY "day02"

bool DEBUG = false;
bool TEST = false;

vector<int8_t> translate( const string & s )
{
    static map<char, int8_t> xlate;
    if( xlate.size() == 0 )
    {
        xlate['r'] = 0;
        xlate['o'] = 1;
        xlate['y'] = 2;
        xlate['g'] = 3;
        xlate['b'] = 4;
        xlate['v'] = 5;
    }
    vector<int8_t> out;
    for( auto c : s )
        out.push_back( xlate[c] );
    return out;
}

int compute( const vector<int8_t> xl )
{
    int pt = 0;
    for( auto i : xl )
    {
        int pos = pt % 6;
        if( i <= pos )
            pt += 6 - (pos - i);
        else
            pt += i - pos;
    }
    return pt;
}

int part1( const string & data )
{
    return compute( translate( data ) );
}

int part2( const string & data )
{
    vector<int8_t> xl = translate(data);
    sort( xl.begin(), xl.end(), [](const int8_t a, int8_t b) {
        return (6-a)%6 < (6-b)%6;
    });
    return compute(xl);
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
    cout << "Part 1: " << part1(input) << "\n";
    cout << "Part 2: " << part2(input) << "\n";
}
