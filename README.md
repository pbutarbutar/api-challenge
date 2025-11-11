# go-service — PDF Report Microservice


This service provides `GET /api/v1/students/:id/report` and returns a PDF built from the Node backend's student JSON.


## Prerequisites
- Node backend running at `http://localhost:5007` (or set `BACKEND_BASE_URL`)
- (Optional) `AUTH_BEARER_TOKEN` if the backend requires auth


## Run (local)
```bash
cp .env.example .env
make tidy && make run
# open in browser or curl
curl -v -o report.pdf http://localhost:8088/api/v1/students/1/report