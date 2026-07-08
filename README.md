# 🚀 DevPulse

> Современный терминальный системный монитор, написанный на Go.

**DevPulse** - это лёгкое и расширяемое TUI-приложение для мониторинга системных ресурсов в режиме реального времени. Проект построен на модульной архитектуре, где каждая метрика реализована в виде независимого виджета.

> ⚠️ Проект находится в активной разработке.

---

# ✨ Возможности

На текущий момент реализовано:

- 🕒 Часы
- 🖥 Мониторинг CPU
- 🧠 Мониторинг RAM
- 💾 Мониторинг диска
- 🌐 Мониторинг сети
- ⚙️ Top Processes
- 📦 Widget Registry
- ⚡ Независимые интервалы обновления виджетов
- 📐 Адаптивная сетка
- ⚙️ Конфигурация через `config.yaml`
- 🎨 Цветные прогресс-бары
- 📊 Нижняя строка состояния

## Интерфейс

```
DevPulse

┌──────────────┐
│ CPU          │
│ ██████░░ 41% │
│ Usage        │
└──────────────┘

┌──────────────┐
│ Memory       │
│ ███████░ 62% │
│ Used: 10/16G │
└──────────────┘

┌──────────────┐
│ Disk         │
│ ████████ 81% │
│ Used: 146/180│
└──────────────┘

──────────────────────────────────────────────────────────────
DevPulse v0.2 │ Widgets: 6 │ Updated: 21:15:48 │ [q] Quit
```

---

## Структура проекта

```
cmd/
    devpulse/

internal/
    config/
    dashboard/
    event/
    system/
    ui/
    widget/

        widgets/
            clock/
            cpu/
            ram/
            disk/
            network/
            processes/
            registry/
```

---

## Конфигурация

Пример `config.yaml`:

```yaml
widgets:
  - clock
  - cpu
  - ram
  - disk
  - network
  - processes
```

Можно включать только нужные виджеты.

---

## Запуск

```bash
git clone https://github.com/emityoffwhite/devpulse.git

cd devpulse

go run ./cmd/devpulse
```

---

## Тестирование

Запуск всех тестов:

```bash
go test ./...
```

---

## Технологии

- Go
- Bubble Tea
- Lip Gloss
- gopsutil

---

## План развития

### v0.3 — Productivity

- 🌡 Мониторинг температуры CPU
- 🔋 Battery Widget
- ⏱ Uptime
- 💻 System Information
- 🎨 Поддержка тем оформления
- ⌨️ Горячие клавиши
- 📄 Несколько страниц Dashboard
- 📊 Улучшенная статусная панель

---

### v0.4 — Developer Dashboard

#### 🐳 Docker

- Запущенные контейнеры
- Использование CPU и RAM контейнерами
- Статус контейнеров
- Быстрый restart/stop контейнера
- Просмотр последних логов

#### 🌿 Git

- Текущая ветка
- Статус рабочего дерева
- Количество изменённых файлов
- Ahead / Behind origin
- Последние коммиты
- Информация о Pull Request

#### ☸ Kubernetes

- Текущий Context
- Namespace
- Pods
- Deployments
- Services
- Использование ресурсов Pod'ами
- Статус кластера

#### ☁ GitHub

- Notifications
- Open Pull Requests
- Assigned Issues
- Workflow Status (GitHub Actions)

---

### v0.5 — Infrastructure

#### 🖥 System

- GPU
- Температура компонентов
- SMART статус дисков
- Скорость чтения/записи дисков
- Сетевая активность
- Мониторинг процессов

#### 🌐 Network

- Публичный IP
- Локальный IP
- DNS
- Ping
- Скорость сети
- Активные подключения
- Использование интерфейсов

#### 💾 Storage

- Использование файловых систем
- Inode Usage
- Mounted Volumes
- USB устройства

---

### v0.6 — DevOps

- Docker Compose
- Podman
- Minikube
- Helm
- Terraform
- Ansible
- SSH Hosts
- Remote Monitoring

---

### v0.7 — Cloud

- AWS
- Azure
- Google Cloud
- DigitalOcean
- Cloudflare
- Vercel
- Railway
- Fly.io

---

### v1.0

- Plugin API
- Пользовательские виджеты
- Marketplace плагинов
- Настраиваемый Dashboard
- Экспорт метрик
- REST API
- Web Dashboard
- Кроссплатформенная поддержка