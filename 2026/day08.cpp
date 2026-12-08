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
    "Seed: abcde\n"
    "Password start: 60\n"
    "Password length: 8";

#define DAY "day08"

bool DEBUG = false;
bool TEST = false;

// Store the key info in globals.

string  seed;
int     start;
int     length;

void parse( string data ) {
    StringVector lines = split(data, "\n");
    auto i = lines[0].find(": ") + 2;
    seed = lines[0].substr(i);
    i = lines[1].find(": ") + 2;
    start = stoi(lines[1].substr(i))-1;
    i = lines[2].find(": ") + 2;
    length = stoi(lines[2].substr(i));
}

// So, we figure out which repeat the character we want is in. 
// That's the same character as the reversed one in the previous repeat.
// We recursively go back to find the base letter.  One at a time.

char getNth( long n ) {
    int L = seed.size();
    if( n < L ) {
        return seed[n];
    }

    // Step s produces characters L + (s-1)*s//2 .. L + (s-1)*s//2 + s
    // which is formed from reversed(S[s-1:s+s-1]).
    // So each cycle through this reduces the length by sqrt.
    auto s = isqrt(n+n-L) - 1;

    // s is a tiny bit short of the target, so bump s until the repeat includes
    // our sequence.

    while( ! between(L+(s-1)*s/2, n, L+s*(s+1)/2)  )
    {
        s ++;
    }

    // What is the index within this repeat?
    auto idx = n-L-(s-1)*s/2;

    // What is the matching index in the previous repeat (counting from the back)?
    auto new_idx = s+s-2-idx;

    if( DEBUG )
        cout << "n=" << n << " s=" << s << " idx=" << idx << " new_idx=" << new_idx << "\n";

    return getNth(new_idx);
}

string getall(long offset) {
    string s(length, ' ');
    for( int i = 0; i < length; i++ )
        s[i] = getNth(start+offset+i);
    return s;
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
    parse(input);

    const long offset2 = 100000000000000;

    cout << "Part 1: " << getall(0) << "\n";
    cout << "Part 2: " << getall(offset2) << "\n";
}
