---
name: onair
description: Liga, desliga ou consulta a placa ON AIR do relógio (scripts/onair.ax). Use quando o usuário pedir "liga o on air", "estou gravando/em live", "volta as redes", "desliga o on air", "o on air está ligado?" ou chamar /onair on|off|status.
argument-hint: on | off | status
---

# ON AIR no relógio

Ligada, a placa ON AIR fica sozinha e fixa na tela. Desligada, as redes voltam a rotacionar. O estado é o `@config on` do script `onair` no relógio e sobrevive a um reboot. Para trocar, o hub não precisa estar rodando: o comando fala direto com o relógio.

## 1. Entender o pedido

- `on`: "liga", "no ar", "vou gravar", "estou em live".
- `off`: "desliga", "volta as redes", "acabou a live".
- `status`: "está ligado?", ou um pedido sem verbo.

Se o pedido for ambíguo, pergunte em vez de adivinhar: a ação muda o que aparece no relógio.

## 2. Executar

Da raiz do repositório (faça `make build` antes, se `bin/awtrix-hub` não existir):

```sh
./bin/awtrix-hub onair on    # ou off
```

Para o status, leia a config do script no relógio. O login vem do `.env`: não imprima os valores.

```sh
(set -a; . ./.env; set +a; curl -s -m 5 -u "$AWTRIX_USER:$AWTRIX_PASS" "$(grep -A3 '^device:' config.yaml | grep -oE 'http://[^" ]+')/api/v1/apps/onair/config") \
  | python3 -c 'import json,sys; print({f["key"]: f["value"] for f in json.load(sys.stdin)["fields"]}["on"])'
```

## 3. Conferir

Depois de `on` ou `off`, espere uns 4 s e veja qual app está na tela (`currentApp` em `GET /api/v1/device`, com o mesmo login):

- com `on`, deve ser `onair` e continuar assim numa segunda leitura alguns segundos depois;
- com `off`, deve ser outro app e mudar com o tempo.

## 4. Quando falha

| Erro | Causa | O que fazer |
|---|---|---|
| `503 ... scripting is off` | o relógio ligou em modo de recuperação (botões laterais apertados no boot) | religue os scripts com `PUT /api/v1/system` e `{"scriptingEnabled":true}`, reinicie (`POST /api/v1/device/reboot`), espere uns 40 s e repita o passo 2. Avise o usuário do que aconteceu |
| `404` | o script não está instalado | `./bin/awtrix-hub deploy --only onair` e repita |
| timeout ou `connection refused` | o relógio está desligado ou fora do Wi-Fi | não insista: peça ao usuário para ligar o relógio (sem apertar os botões laterais) |
| `401` | login errado ou ausente | confira `AWTRIX_USER`/`AWTRIX_PASS` no `.env`, sem mostrar os valores |

## 5. Responder

Em uma linha: o estado novo e o que o relógio mostra agora (por exemplo, "ON AIR no ar, só a placa na tela"). Se houve recuperação, diga qual foi.

Com o hub rodando (`api.addr` definido), a mesma troca existe por HTTP: `POST /api/v1/mode?onair=true|false` e `GET /api/v1/mode`.
