# pm — простой пакетный менеджер (SSH + tar.gz)

## Установка
```bash
make tidy && make build
```

## Примеры
```bash
# Сборка и локальное сохранение
./bin/pm create ./configs/packet.json -out ./dist

# Сборка и загрузка на SSH-сервер
./bin/pm create ./configs/packet.json \
  -ssh-host your.host -ssh-user ubuntu -ssh-key ~/.ssh/id_rsa -remote-dir /var/pm_repo

# Обновление (скачать и распаковать)
./bin/pm update ./configs/packages.json \
  -ssh-host your.host -ssh-user ubuntu -ssh-key ~/.ssh/id_rsa -remote-dir /var/pm_repo -dest ./vendor
```

## Структура репозитория на сервере
```
/var/pm_repo/<name>/<version>/<name>-<version>.tar.gz
/var/pm_repo/<name>/<version>/meta.json
```