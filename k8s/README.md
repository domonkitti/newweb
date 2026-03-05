# Kubernetes / Rancher deploy (2 services)

This project runs as:
- **Go API** (port 8080): /api/*
- **Next.js** (port 3000): UI

## Recommended: mount Excel/JSON files (so you can update without rebuilding images)

Put your files on a PersistentVolume (PVC) and mount to `/data` in the API pod, then set:
- ITEMS_XLSX=/data/items.xlsx
- KITS_XLSX=/data/kits.xlsx
- RULES_JSON=/data/rules.json
- SYNONYMS_JSON=/data/synonyms.json

Manifests in this folder include **both** options:
- `deployment-api.yaml` (has a ready-to-use PVC mount section; uncomment it)
- `pvc-data.yaml` (example PVC)

## Apply (example)
1) Build & push images:
   - api image: `<REGISTRY>/search-api:<TAG>`
   - web image: `<REGISTRY>/search-web:<TAG>`

2) Replace image names in `deployment-*.yaml`, then:
   - kubectl apply -f k8s/namespace.yaml
   - kubectl apply -n searchable-from-book -f k8s/

## Excel update notes
See `backend/internal/excel_items.go` and `backend/internal/kits.go` comments for the exact column mapping.
