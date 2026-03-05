# searchable-from-book (Next.js + Go/Gin)

## Data files (Excel / JSON)
Put your files here (defaults):
- `backend/data/items.xlsx`
- `backend/data/kits.xlsx`
- `backend/data/rules.json`
- `backend/data/synonyms.json` (optional)

> Updating Excel: you can add new rows freely.  
> If you reorder columns, update the column constants in `backend/internal/excel_items.go`.

## Run backend (dev)
```bash
cd backend
go mod tidy
go run ./cmd/server
```

Backend health:
- http://127.0.0.1:8080/api/health

## Run frontend (dev)
```bash
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

Open:
- http://localhost:3000

## Production (Rancher / Kubernetes)
See `k8s/README.md` for manifests and recommended setup (Ingress routes `/api` to Go, `/` to Next).
