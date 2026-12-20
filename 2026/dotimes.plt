set datafile separator ","
set xrange [1:12]
plot "times.csv" using ($0+1):1 with linespoints linecolor rgb "red" title "Python",\
     "times.csv" using ($0+1):2 with linespoints linecolor rgb "#080" title "C++",\
     "times.csv" using ($0+1):3 with linespoints linecolor rgb "blue" title "Go"
pause mouse keypress
