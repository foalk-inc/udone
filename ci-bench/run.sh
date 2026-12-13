#!/usr/bin/env bash
# Runs udone test on the generated app once and appends a row of timings to
# $RUNNER_TEMP/timings.tsv. Usage: run.sh OPTION LABEL [udone test flags...]
set -u
option=$1 label=$2
shift 2
UDONE=$PWD/bench/udone APP=$PWD/bench/app UDONE_CACHE=$PWD/bench/cache
RUNNER_TEMP=${RUNNER_TEMP:-/tmp}
out="$RUNNER_TEMP/$option-$label.out" err="$RUNNER_TEMP/$option-$label.err"
start=$(date +%s.%N)
UDONE_TIMINGS=1 "$UDONE" test -cache "$UDONE_CACHE" "$@" "$APP" >"$out" 2>"$err"
code=$?
end=$(date +%s.%N)
secs() { # the seconds of a Go duration such as 288ms or 5.994s or 1m2.5s
  awk -v d="$1" 'BEGIN { if (d == "") { print ""; exit }
    s = 0; if (match(d, /[0-9.]+m[^s]/)) { s += substr(d, RSTART, RLENGTH - 2) * 60; d = substr(d, RSTART + RLENGTH - 1) }
    if (d ~ /ms$/) s += d / 1000; else if (d ~ /s$/) s += d + 0; printf "%.2f", s }' | sed 's/\.\([0-9][0-9]\).*/.\1/'
}
browser=$(secs "$(sed -n 's/.*browser .* started in \(.*\)$/\1/p' "$err" | head -1)")
ready=$(secs "$(sed -n 's/.*server ready in \(.*\)$/\1/p' "$err" | head -1)")
files=$(secs "$(sed -n 's/.* files in \(.*\)$/\1/p' "$err" | head -1)")
fetched=$(sed -n 's/.*chrome-headless-shell [0-9.]*: \(fetched.*\)$/\1/p' "$err" | head -1)
version=$(sed -n 's/.*browser version \(.*\)$/\1/p' "$err" | head -1)
ok=$(grep -c '^ok ' "$out")
failed=$(grep -c '^FAIL	' "$out")
wall=$(awk -v a="$start" -v b="$end" 'BEGIN { printf "%.2f", b - a }')
printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$option" "$label" "$wall" "$browser" "$ready" "$files" "$ok" "$failed" "$code" "$version" "$fetched" >>"$RUNNER_TEMP/timings.tsv"
echo "$option $label: exit $code, wall ${wall}s, browser ${browser}s, server ${ready}s, files ${files}s, ok $ok, failed $failed, $version $fetched"
grep -v '^ok ' "$out" | head -40
tail -20 "$err"
exit 0
