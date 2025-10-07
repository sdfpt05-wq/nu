## check list

- Install 
    - [Golang](https://golang.org/doc/install)
    - [postgres](https://www.digitalocean.com/community/tutorials/how-to-install-and-use-postgresql-on-ubuntu-20-04)
    - [caddy](https://caddyserver.com/docs/install)

- Pull source to server and install dependencies 
- Build source `go build -o nu_device_manager`
- Create postgres database and migrate
- Create appropriate `.env` see source `README.md`


## Setup
```bash
sudo groupadd --system nu_device_manager

sudo useradd --system \
    --gid nu_device_manager \
    --create-home \
    --home-dir /home/nu_device_manager \
    --shell /usr/sbin/nologin \
    --comment "nu_device_manager web server" \
    nu_device_manager
```

## Proxy Certs

To create certs, make sure the folder `certs` exists at the root of the project `mkdir certs`, use the command to generate a cert for domain `api.nu.proxy.m-vend.dev`

```bash
openssl req -x509 -nodes -days 365 -newkey rsa:2048\
--keyout=certs/api.nu.proxy.m-vend.dev.key\
--out=certs/api.nu.proxy.m-vend.dev.crt
```

## Service

### NU Device Manager

API Https server on port `443` domain `api.nu.devicemanager.m-vend.dev`

File `/etc/systemd/system/nu_device_manager.service`

contents [nu_device_manager.service](./nu_device_manager.service)


### NU Proxy

Proxy API Https server on port `4443` domain `api.nu.proxy.m-vend.dev`

File `/etc/systemd/system/nu_proxy.service`

contents [nu_proxy.service](./nu_proxy.service)


### NU Mock Server

NU mock server on port `8004` domain `api.nu.proxy.m-vend.dev`

File `/etc/systemd/system/nu_mock_server.service`

contents [nu_mock_server.service](./nu_mock_server.service)





### Start and Enable Service
```bash
#devicemanager
sudo systemctl start nu_device_manager
sudo systemctl enable nu_device_manager
sudo systemctl status nu_device_manager
#proxy
sudo systemctl start nu_proxy
sudo systemctl enable nu_proxy
sudo systemctl status nu_proxy
```

### Reloading the service
- if you make changes to the service file, reload the daemon to reread the service definition.

```bash
#for example nu_device_manager.service
sudo systemctl daemon-reload
sudo systemctl restart  nu_device_manager.service
```

## Caddy

Version `v2.3.0-rc.1`

For installation instructions [see](https://caddyserver.com/docs/install) 

Use the service file [caddy.service](./caddy.service)

create [Caddyfile](./Caddyfile) in `/etc/caddy/Caddyfile`

To reload

```bash
caddy validate
caddy reload
```

Caddy will auto-generate the certs for you using let's encrypt

## Troubleshooting

- Check the application logs by typing: `sudo journalctl  -u nu_device_manager`

- Check the caddy logs by typing: `sudo journalctl -u caddy`

- Restart service after rebuilding source
```
sudo systemctl restart nu_device_manager
```
- If you change service files, reload the daemon and restart the process by typing:
```
sudo systemctl daemon-reload
sudo systemctl restart  nu_device_manager
```

- If using caddy,  `caddy reload`
