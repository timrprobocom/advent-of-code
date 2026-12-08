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
    "A is at 10606,13707\n"
    "B is +17,-161 from A\n"
    "C is -91,+60 from D\n"
    "E is at 10379,13888\n"
    "G is +0,-0 from H\n"
    "SHOVEL is between F and C\n"
    "F is at 9960,13817\n"
    "D is between E and B";

#define DAY "day07"

bool DEBUG = false;
bool TEST = false;


typedef map<string,complex<float>> Row;
typedef map<string,Row> Grid;

// We construct a matrix of linear equations, using complex
// numbers to store the X,Y coordinates.  We then solve it
// using Gaussian elimination.

complex<float> makec( string & s ) 
{
    StringVector parts = split(s, ",");
    return complex<float>( stof(parts[0]), stof(parts[1]) );
}

// Gaussian elimination.

const float epsilon = 1e-9;

bool nonzero( complex<float> v ) {
    return abs(v) > epsilon;
}

void elim( Row & a, const Row & b, const string & p )
{
    complex<float> f = a[p];
    if( nonzero(f) )
        for( auto && k : b )
            a[k.first] -= k.second * f;
}

Grid gaussian( const StringVector & data )
{
    Grid rows;
    for( auto line : data )
    {
        // Convert each line into an equation.  Remember this.

        auto parts = split(line, " ");
        Row row;
        if( parts[2] == "at" ) {
            row[parts[0]] = 1;
            row[""] = makec(parts[3]);
        } else if( parts[3] == "from" ) {
            row[parts[0]] = 1;
            row[parts[4]] = -1;
            row[""] = makec(parts[2]);
        } else if( parts[2] == "between" ){
            row[parts[0]] = 2;
            row[parts[3]] = -1;
            row[parts[5]] = -1;
            row[""] = 0;
        }

        // Reduce.

        for( auto & kv : rows )
        {
            elim( row, kv.second, kv.first );
        }

        // Pick the first match to reduce again.
        //

        string p;
        for( auto & kv : row )
        {
            if( kv.first.size() > 0 && nonzero(kv.second) )
            {
                p = kv.first;
                break;
            }
        }

        if( p.size() > 0 ) {
            complex<float>c = row[p];
            for( auto & kv : row )
                row[kv.first] /= c;
        }
        for( auto & kv : rows ) {
            elim(kv.second, row, p);
        }

        rows[p] = row;
    }

    return rows;
}


complex<float> part1( Grid & rows, const string & look ) 
{
    return rows[look][""];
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
    Grid rows = gaussian( split(input, "\n") );

    auto p1 = part1(rows, "SHOVEL");
    cout << "Part 1: (" << int(p1.real()) << ", " << int(p1.imag()) << ")\n";
    if( !TEST )
    {
        p1 = part1(rows, "X");
        cout << "Part 2: (" << int(p1.real()) << ", " << int(p1.imag()) << ")\n";
    }
}
