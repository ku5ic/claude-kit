# Metric thresholds

Each breach is a `warning` signal, never a hard limit. Warn when code goes past one:

- Function size: over 50 lines without a clear single job.
- Nesting: conditionals nested deeper than 3.
- Branches: more than 7 distinct branches in one function.
- File size: over 500 lines, unless genuinely one cohesive unit.
