#!/bin/bash

echo "════════════════════════════════════════════════════════════"
echo "  CLARE'S VOGUE - BACKEND TEST SCRIPT"
echo "════════════════════════════════════════════════════════════"
echo ""

# Check if database exists
echo "1️⃣  Checking PostgreSQL connection..."
psql -U clare_vogue_migration -d clare_vogue -c "SELECT 1" > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "   ✅ PostgreSQL database connected"
else
    echo "   ❌ Cannot connect to database"
    echo "   Please set up the database first:"
    echo "   psql -U postgres"
    echo "   Then create the database (see docs/QUICK_START.md)"
    exit 1
fi

echo ""
echo "2️⃣  Checking for processes on port 5000..."
lsof -i :5000 > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "   ⚠️  Port 5000 already in use, killing..."
    lsof -i :5000 | tail -1 | awk '{print $2}' | xargs kill -9
    sleep 1
fi

echo ""
echo "3️⃣  Starting backend server..."
cd /Users/mac/GOLANG\ PROJECTS/clare-vogue/apps/backend
npm run start:dev > /tmp/backend.log 2>&1 &
BACKEND_PID=$!
echo "   Backend PID: $BACKEND_PID"

# Wait for backend to start
sleep 8

echo ""
echo "4️⃣  Testing health endpoint..."
HEALTH=$(curl -s http://localhost:5000/api/v1/health)
if echo $HEALTH | grep -q "ok"; then
    echo "   ✅ Health check passed"
    echo "   Response: $HEALTH"
else
    echo "   ❌ Health check failed"
    echo "   Backend logs:"
    tail -20 /tmp/backend.log
    exit 1
fi

echo ""
echo "5️⃣  Testing signup endpoint..."
SIGNUP=$(curl -s -X POST http://localhost:5000/api/v1/auth/sign-up \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "TestPassword123!",
    "fullName": "Test User",
    "phone": "+2341234567890"
  }')

if echo $SIGNUP | grep -q "confirmationRequired\|error"; then
    echo "   ✅ Signup endpoint responding"
    echo "   Response: $(echo $SIGNUP | head -c 150)..."
else
    echo "   ⚠️  Unexpected response"
fi

echo ""
echo "════════════════════════════════════════════════════════════"
echo "  ✅ BACKEND IS RUNNING"
echo "════════════════════════════════════════════════════════════"
echo ""
echo "Frontend: http://localhost:5001"
echo "Backend:  http://localhost:5000"
echo "API Docs: http://localhost:5000/api/v1"
echo ""
echo "Backend running with PID: $BACKEND_PID"
echo "To stop: kill $BACKEND_PID"
echo ""
echo "Press Ctrl+C to stop this script (backend continues running)"
echo ""

# Keep script running
wait $BACKEND_PID
