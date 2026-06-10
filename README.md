# IoT-vit — Virtual IoT Device for ThingsBoard

A virtual IoT device in Go for **Lab 1 (IT6130 — Lập trình và ảo hóa cho IoT)**.
It covers all three exercises in one binary:

| Exercise | What it does | Where |
|---|---|---|
| Bài tập 1 | Provision device **via MQTT** (`/provision/request` → `ACCESS_TOKEN`) | `internal/provision` |
| Bài tập 2 | Send telemetry via **MQTT** (`v1/devices/me/telemetry`) | `internal/transport/mqtt.go` |
| Bài tập 3 | Send telemetry via **HTTP** (`POST /api/v1/$TOKEN/telemetry`) | `internal/transport/http.go` |

The telemetry uplink is selected with the `TB_TRANSPORT` env variable
(`mqtt` or `http`); the device pushes a simulated reading (`temperature`,
`humidity`) every `TELEMETRY_INTERVAL` over the chosen protocol.

## Project layout

```
cmd/device/            entrypoint: provisioning + parallel send loops
internal/config/       .env loading, token persistence
internal/provision/    MQTT device provisioning (Bài tập 1)
internal/sensor/       simulated sensor readings
internal/transport/    Sender interface + MQTT/HTTP implementations
```

## Setup

1. Create an account on [thingsboard.cloud](https://thingsboard.cloud) (or use a self-hosted server).
2. In the ThingsBoard UI: **Device profiles → (your profile) → Device provisioning**
   → enable *Allow to create new devices* and copy the **provision key** and **secret**.
3. Fill in `.env`:

   ```env
   TB_PROVISION_KEY=<your key>
   TB_PROVISION_SECRET=<your secret>
   TB_DEVICE_NAME=my-device-01
   ```

4. Pick the protocol and run:

   ```env
   TB_TRANSPORT=mqtt   # or: http
   ```

   ```sh
   make run
   ```

On the first run the device has no `TB_ACCESS_TOKEN`, so it provisions itself
over MQTT and writes the received token back into `.env`. Every later run
reuses that token and goes straight to sending telemetry.

## Verify (Lab 1 · Kiểm tra)

ThingsBoard → **Devices** → select the device → **Latest telemetry**:
`temperature` and `humidity` should update every `TELEMETRY_INTERVAL`.
Switch `TB_TRANSPORT` between `mqtt` and `http` and restart to compare the
two protocols. Try adding a simple time-series chart widget.

## How it works

- **Provisioning (MQTT):** connect with username `provision`, subscribe to
  `/provision/response`, publish `{deviceName, provisionDeviceKey,
  provisionDeviceSecret}` to `/provision/request`, read `credentialsValue`
  from the response.
- **MQTT telemetry:** the access token is used as the MQTT **username**;
  payloads are published to `v1/devices/me/telemetry`.
- **HTTP telemetry:** the access token is part of the **URL**;
  payloads are POSTed to `{TB_HTTP_BASE_URL}/api/v1/{TOKEN}/telemetry`.
- Press `Ctrl+C` for a graceful shutdown (both loops stop, MQTT disconnects).
