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

const string test = "[9] [*9] [/2] [1->9] [oct] [bksp]";

#define DAY "day05"

bool DEBUG = false;
bool TEST = false;

typedef set<string> StringSet;

string to_octal( int n ) {
    if( n == 0 )
        return "0";
    string out;
    while( n )
    {
        out += '0' + (n & 7);
        n /= 8;
    }
	reverse(out.begin(), out.end());
    return out;
}

string execute( string acc, string btn )
{
    if( DEBUG )
        cout << acc << " thru " << btn;
    btn = btn.substr(1, btn.size()-2);

    string out = acc;
    if( btn.size() == 1 ) {
        if( acc == "0" )
            out = btn;
        else
            out += btn;
    } else if( btn == "bksp" ) {
        if( acc.size() > 1 )
            out = acc.substr( 0, acc.size()-1 );
        else
            out = string("0");
    } else if( btn == "oct" ) {
        out = to_octal(stoi(acc));
    } else if( btn[0] == '*' ) {
        out = to_string( stoi(acc) * (btn[1] - '0') );
    } else if( btn[0] == '/' ) {
        out = to_string( stoi(acc) / (btn[1] - '0') );
    } else if( btn.substr(1,2) == "->" ) {
        replace( out.begin(), out.end(), btn[0], btn[3] );
    } else {
        cout << "WHAT???\n";
    }
    if( DEBUG )
        cout << " gives " << out << "\n";
    if( out.size() >= 5 )
        return acc;

    return out;
}

StringSet cycle( string acc, const StringVector & data ) 
{
    StringSet keep;
    for( auto btn : data )
    {
        string res = execute(acc, btn);
        keep.insert( res );
    }
    return keep;
}


// It only takes 11 cycles for my input, 15 for the test input.

StringSet doall( const StringVector & data, int n )
{
    StringSet keep;
    StringSet last;
    keep.insert("0");
    last.insert("0");
    for( int i = 0; i < n; i++ )
    {
        StringSet nxt;
        for( auto val : last )
            for( auto item : cycle(val, data))
                nxt.insert(item);

        if( nxt.size() == last.size() )
            break;
        last = nxt;
        for( auto item : last )
            keep.insert( item );
    }
    return keep;
}


int part1( const StringVector & data )
{
    StringSet many = doall( data, 3 );
    int sum = 0;
    for( auto row : many )
        sum += stod(row);
    return sum;
}

int part2( const StringVector & data )
{
    StringSet many = doall( data, 100 );
    int sum = 0;
    for( auto row : many )
        sum += stod(row);
    return sum;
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
    StringVector data = split(input, " ");
    cout << "Part 1: " << part1(data) << "\n";
    cout << "Part 2: " << part2(data) << "\n";
}
