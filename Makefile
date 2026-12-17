.PHONY: help run test frontend build-all release docker-up docker-down clean

help:
	@echo "Targets: run test frontend build-all release docker-up docker-down clean"

run:
	cd backend && go run ./cmd/server

test:
	cd backend && go vet ./... && go test ./...

frontend:
	cd frontend && pnpm install --frozen-lockfile && pnpm run build
	rm -rf backend/web/dist
	cp -a frontend/out backend/web/dist

OS_ARCH := linux/amd64 linux/arm64 linux/386 windows/amd64 windows/arm64 windows/386

build-all:
	@mkdir -p release
	@failed=""; \
	for pair in $(OS_ARCH); do \
		os=$${pair%/*}; arch=$${pair#*/}; \
		ext=""; if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		out="release/library-$$os-$$arch$$ext"; \
		echo "building $$out"; \
		if ! (cd backend && CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags "-s -w" -o "../$$out" ./cmd/server); then \
			failed="$$failed $$os/$$arch"; \
			rm -f "$$out"; \
		fi; \
	done; \
	if [ -n "$$failed" ]; then echo "skipped:$$failed"; fi

release: build-all
	@printf '%s\n' \
		'اجرای برنامه کتابخانه دانشگاه' \
		'' \
		'ویندوز: روی فایل library-windows-amd64.exe دوبار کلیک کنید.' \
		'لینوکس: chmod +x library-linux-amd64 سپس ./library-linux-amd64' \
		'سپس مرورگر را روی http://localhost:8080 باز کنید.' \
		'' \
		'حساب‌های نمونه:' \
		'مدیر: admin / admin123' \
		'عضو: ali / member123' \
		> release/RUN.txt

docker-up:
	docker compose up --build

docker-down:
	docker compose down

clean:
	rm -rf release
	rm -rf frontend/.next frontend/out
	rm -f backend/library backend/*.db
