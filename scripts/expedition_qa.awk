# Forward the entire proof or profile log, including shutdown diagnostics
# after the last capture. Remove terminal colours only from the test string.
{
    print
    fflush()
    line = $0
    gsub(/\033\[[0-9;]*m/, "", line)
    if (line ~ /^[[:space:]]*(SCRIPT ERROR|ERROR):/ ||
        line ~ /^[[:space:]]*WARNING: .*([Ll]eaked|still in use at exit)/)
        failed = 1
}
END {
    if (failed) {
        print "Expedition QA failed. Check Godot errors and shutdown leaks above."
        exit 1
    }
}
