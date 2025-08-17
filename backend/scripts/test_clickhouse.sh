#!/bin/bash

# Test ClickHouse connection with analytics user
echo "Testing ClickHouse connection..."

# Test basic connection
curl -u analytics:password123 'http://localhost:8123/?query=SELECT%201%20FORMAT%20JSON'

echo -e "\n\nTesting analytics database access..."

# Test analytics database access
curl -u analytics:password123 'http://localhost:8123/?query=SHOW%20TABLES%20FROM%20analytics%20FORMAT%20TSV'

echo -e "\n\nTesting specific table access..."

# Test if page_views table exists
curl -u analytics:password123 'http://localhost:8123/?query=DESCRIBE%20analytics.page_views%20FORMAT%20JSON'

echo -e "\n\nClickHouse test completed!"
