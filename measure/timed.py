import resource, subprocess, sys, time

start = time.monotonic()
code = subprocess.call(sys.argv[2:])
print("%s: wall=%.1fs maxrss=%dMB exit=%d" % (sys.argv[1], time.monotonic() - start, resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss // 1024, code), file=sys.stderr)
