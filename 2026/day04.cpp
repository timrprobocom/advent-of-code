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
    "rgbrgbrgbr\n"
    "?rv\n"
    "o??v???y\n"
    "??bg?v??\n"
    "??b?????\n"
    "???";

const string test2 = 
    "rro??\n"
    "?g\n"
    "?g???\n"
    "??r?????\n"
    "??g?\n"
    "??\n"
    "yy?v?o\n"
    "???v\n"
    "b?g??\n"
    "?y??v?or\n"
    "????r?o\n"
    "??\n"
    "?????\n"
    "?r??v?r";

#define DAY "day04"

bool DEBUG = false;
bool TEST = false;

string onerow( string row ) {
    vector<char> must;
    for( int clen = 1; clen <= row.size(); clen++ ) 
    {
        must = vector<char>(clen, '?');
        bool fail = false;
        for( int i = 0; i < row.size(); i++ ) 
        {
            int ix = i % clen;
            char c = row[i];
            if( c == '?' )
                continue;
            if( must[ix] == '?' )
                must[ix] = c;
            else if( must[ix] != c ) {
                fail = true;
                break;
            }
        }
        if( !fail ) 
            break;
    }
    replace(must.begin(), must.end(), '?','r');
    return string(must.begin(), must.end());
}


int part1( const StringVector & data )
{
    int sum = 0;
    for( auto row : data )
        sum += onerow(row).size();
    return sum;
}

int part2( const StringVector & data )
{
    string out = accumulate( data.begin(), data.end(), string());
    return onerow(out).size();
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
    StringVector data = split(input);
    cout << "Part 1: " << part1(data) << "\n";
    cout << "Part 2: " << part2(data) << "\n";
}
