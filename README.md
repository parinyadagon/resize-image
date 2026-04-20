# resize-image

A CLI tool for batch-resizing images using a concurrent worker pipeline.

## Requirements

- Go 1.25 or later

## Installation

```bash
git clone <your-repo-url>
cd resize-image
go build -o resize-image .
```

## Usage

```
./resize-image [flags]
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-input` | `./images` | Input directory containing source images |
| `-output` | `./output` | Output directory for resized images |
| `-width` | `300` | Target width in pixels (`0` = auto, preserves aspect ratio) |
| `-height` | `0` | Target height in pixels (`0` = auto, preserves aspect ratio) |
| `-workers` | number of CPUs | Number of concurrent worker goroutines |
| `-force` | `false` | Re-process images that already exist in the output directory |

> At least one of `-width` or `-height` must be greater than `0`.

## Examples

```bash
# Resize to 800px wide, auto height (preserves aspect ratio)
./resize-image -width 800

# Resize to 600px tall, auto width
./resize-image -height 600

# Resize to exact 1920x1080
./resize-image -width 1920 -height 1080

# Custom input/output directories with 4 workers
./resize-image -input ./photos -output ./photos-resized -width 1280 -workers 4

# Re-resize all images even if output already exists
./resize-image -width 1920 -force
```

## Supported Formats

| Format | Extensions |
|--------|-----------|
| JPEG | `.jpg`, `.jpeg` |
| PNG | `.png` |
| GIF | `.gif` |

## Notes

- **Idempotent** — if an output file already exists, it is skipped (use `-force` to override).
- **Force re-process** — `-force` flag overrides existing output files with new dimensions.
- **Graceful shutdown** — pressing `Ctrl+C` cancels in-progress work cleanly.
- **Exit code** — exits with code `1` if any job fails (CI/CD friendly).
- Resampling uses the **Lanczos** filter for high-quality downscaling.

## TODO

### Web Server & Dashboard

- [ ] **REST API** — `POST /resize` รับ upload รูปแล้วคืนไฟล์ที่ resize แล้ว
- [ ] **Batch API** — `POST /resize/batch` resize หลายรูปพร้อมกัน
- [ ] **Health check** — `GET /health` สำหรับ load balancer / k8s probe
- [ ] **Dashboard UI** — หน้าเว็บสำหรับ upload รูปและดูผลลัพธ์
  - [ ] Drag & drop upload
  - [ ] Preview ก่อน/หลัง resize
  - [ ] เลือก width / height / format
  - [ ] Progress bar แสดงสถานะ
  - [ ] Re-resize รูปที่ผ่านมาแล้วด้วย dimension ใหม่ได้
- [ ] **Job History** — แสดงประวัติ jobs ที่ผ่านมาใน dashboard
- [ ] **Download** — ดาวน์โหลดรูปที่ resize แล้ว หรือ zip ทั้งหมด

### CLI Improvements

- [x] `-force` flag — re-resize รูปที่มี output อยู่แล้วด้วย dimension ใหม่
- [ ] `-quality` flag — กำหนด JPEG compression quality (default 85)
- [ ] `-format` flag — แปลง format เช่น PNG → WebP
- [ ] รองรับ WebP output format
- [ ] `--dry-run` — แสดงรายการที่จะ resize โดยไม่ทำจริง

### Infrastructure

- [ ] Docker image สำหรับ deploy
- [ ] GitHub Actions CI — build + test อัตโนมัติ

## Project Structure

```
resize-image/
├── main.go                  # Entry point, CLI flags, orchestration
├── go.mod
├── images/                  # Default input directory
├── output/                  # Default output directory
└── internal/
    ├── job/
    │   └── job.go           # Job and ResizeConfig types
    ├── loader/
    │   └── loader.go        # Scans input dir, emits jobs to channel
    ├── pipeline/
    │   └── pipeline.go      # Fan-out worker pool
    └── resizer/
        └── resizer.go       # Opens, resizes, and saves each image
```
