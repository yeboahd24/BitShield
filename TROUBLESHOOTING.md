# Troubleshooting Frontend Issues

## If frontend won't start in WSL/Linux:

### Option 1: Use Docker for Frontend (Recommended)
```bash
./docker-frontend-dev.sh
```

### Option 2: Use the Full Docker Compose
```bash
make start
# This starts everything in Docker containers
```

### Option 3: Manual npm troubleshooting
```bash
cd frontend
sudo rm -rf node_modules package-lock.json
sudo npm cache clean --force
npm install --legacy-peer-deps
npm start
```

### Option 4: Use a different port
```bash
cd frontend
npx ng serve --port 4201
# Then access at http://localhost:4201
```

### Option 5: Windows direct (if using WSL)
If you're in WSL, try running the frontend directly in Windows:
1. Open Windows Terminal/PowerShell
2. Navigate to your project folder
3. `cd frontend`
4. `npm install`
5. `npm start`

## Common Issues:

### "Can't reach site" 
- Check if process is actually running: `./check-services.sh`
- Try different port: `npx ng serve --port 4201`
- Use Docker: `./docker-frontend-dev.sh`

### NPM hanging or slow
- Clear cache: `npm cache clean --force`
- Use legacy peer deps: `npm install --legacy-peer-deps`
- Try Docker approach

### Permission errors in WSL
- Run with sudo for cleanup: `sudo rm -rf node_modules`
- Use Docker to avoid permission issues

### Port already in use
```bash
# Kill processes on port 4200
lsof -ti:4200 | xargs kill -9
# Or use different port
npx ng serve --port 4201
```

## Quick Solutions:

**Just want to see it working?**
```bash
make start  # Uses Docker for everything
```

**Want development mode?**
```bash
./docker-frontend-dev.sh  # Frontend in Docker
# Backend: make backend-only (in another terminal)
```