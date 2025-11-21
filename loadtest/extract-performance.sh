#!/bin/bash

# Extract execution times from EXPLAIN ANALYZE CSV outputs
# Usage: ./extract-performance.sh

cd "$(dirname "$0")"

printf "%-25s | %s\n" "Query" "Execution Time"
printf "%-25s-|-%s\n" "-------------------------" "---------------"

# Query 1: Bounce Rate
file="EXPLAIN__ANALYZE__BUFFERS__WITH_daily_se.csv"
if [ -f "$file" ]; then
    time=$(grep "Execution Time:" "$file" | awk '{print $3, $4}')
    printf "%-25s | %s\n" "Bounce Rate" "$time"
fi

# Query 2: Page Views & Visitors
file="EXPLAIN__ANALYZE__BUFFERS__SELECT_DATE_t.csv"
if [ -f "$file" ]; then
    time=$(grep "Execution Time:" "$file" | awk '{print $3, $4}')
    printf "%-25s | %s\n" "Page Views & Visitors" "$time"
fi

# Query 3: Session Duration
file="EXPLAIN__ANALYZE__BUFFERS__WITH_session.csv"
if [ -f "$file" ]; then
    time=$(grep "Execution Time:" "$file" | awk '{print $3, $4}')
    printf "%-25s | %s\n" "Session Duration" "$time"
fi

# Query 4: Top Paths
file="EXPLAIN__ANALYZE__BUFFERS__WITH_path_ses.csv"
if [ -f "$file" ]; then
    time=$(grep "Execution Time:" "$file" | awk '{print $3, $4}')
    printf "%-25s | %s\n" "Top Paths" "$time"
fi

# Query 5: Top Sources
file="EXPLAIN__ANALYZE__BUFFERS__SELECT_CASE_W.csv"
if [ -f "$file" ]; then
    time=$(grep "Execution Time:" "$file" | awk '{print $3, $4}')
    printf "%-25s | %s\n" "Top Sources" "$time"
fi

# Query 6: Top Device Types
file="EXPLAIN__ANALYZE__BUFFERS__SELECT_COALES.csv"
if [ -f "$file" ]; then
    time=$(grep "Execution Time:" "$file" | awk '{print $3, $4}')
    printf "%-25s | %s\n" "Top Device Types" "$time"
fi

# Query 7: Top Operating Systems
file="EXPLAIN__ANALYZE__BUFFERS__SELECT_COALES_1.csv"
if [ -f "$file" ]; then
    time=$(grep "Execution Time:" "$file" | awk '{print $3, $4}')
    printf "%-25s | %s\n" "Top Operating Systems" "$time"
fi

# Query 8: Top Browsers
file="EXPLAIN__ANALYZE__BUFFERS__SELECT_COALES_2.csv"
if [ -f "$file" ]; then
    time=$(grep "Execution Time:" "$file" | awk '{print $3, $4}')
    printf "%-25s | %s\n" "Top Browsers" "$time"
fi

# Query 9: Top Countries
file="EXPLAIN__ANALYZE__BUFFERS__SELECT_COALES_3.csv"
if [ -f "$file" ]; then
    time=$(grep "Execution Time:" "$file" | awk '{print $3, $4}')
    printf "%-25s | %s\n" "Top Countries" "$time"
fi

echo ""
total=$(grep -h "Execution Time:" EXPLAIN__ANALYZE__BUFFERS__*.csv | awk '{sum+=$3} END {printf "%.2f ms (%.2f seconds)", sum, sum/1000}')
printf "%-25s | %s\n" "Total" "$total"
