# System Monitor MQTT Publisher

This is a separate MQTT publisher project for the system information assignment.

It publishes JSON messages to `system/info` by default with:

- `device_id`
- `hostname`
- `cpu_percent`
- `ram_percent`
- `disk_percent`
- `timestamp`

Run on host:

```bash
uv run python main.py
```

Build the Docker image:

```bash
docker build -t system-monitor-app:1.0 .
```

Run the container:

```bash
docker run -it --rm \
  --name system-monitor-01 \
  --network iot-net \
  -e MQTT_BROKER=mqtt-broker \
  -e MQTT_PORT=1883 \
  -e MQTT_TOPIC=system/info \
  -e DEVICE_ID=system-monitor-01 \
  -e PUBLISH_INTERVAL=3 \
  system-monitor-app:1.0
```

Subscribe to the topic:

```bash
mosquitto_sub -h localhost -p 1883 -t "system/info"
```

Subscribe to all system topics:

```bash
mosquitto_sub -h localhost -p 1883 -t "system/#"
```
