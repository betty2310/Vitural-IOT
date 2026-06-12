import json
import os
import socket
import time
from datetime import datetime, timezone

import paho.mqtt.client as mqtt
import psutil


MQTT_BROKER = os.getenv("MQTT_BROKER", "localhost")
MQTT_PORT = int(os.getenv("MQTT_PORT", "1883"))
MQTT_TOPIC = os.getenv("MQTT_TOPIC", "system/info")
DEVICE_ID = os.getenv("DEVICE_ID", socket.gethostname())
PUBLISH_INTERVAL = float(os.getenv("PUBLISH_INTERVAL", "3"))
RECONNECT_INTERVAL = float(os.getenv("RECONNECT_INTERVAL", "5"))


def create_system_info() -> dict[str, float | str]:
    return {
        "device_id": DEVICE_ID,
        "hostname": socket.gethostname(),
        "cpu_percent": psutil.cpu_percent(interval=0.1),
        "ram_percent": psutil.virtual_memory().percent,
        "disk_percent": psutil.disk_usage("/").percent,
        "timestamp": datetime.now(timezone.utc).isoformat(),
    }


def connect_with_retry(client: mqtt.Client) -> None:
    while True:
        try:
            print(f"Connecting to MQTT broker at {MQTT_BROKER}:{MQTT_PORT} ...")
            client.connect(MQTT_BROKER, MQTT_PORT, keepalive=60)
            return
        except OSError as error:
            print(
                "Cannot connect to MQTT broker "
                f"({error}). Retrying in {RECONNECT_INTERVAL:g} seconds..."
            )
            time.sleep(RECONNECT_INTERVAL)


def main() -> None:
    client = mqtt.Client(mqtt.CallbackAPIVersion.VERSION2, client_id=DEVICE_ID)
    connect_with_retry(client)
    client.loop_start()

    print(f"Publishing system information to topic: {MQTT_TOPIC}")

    try:
        while True:
            payload = json.dumps(create_system_info())
            result = client.publish(MQTT_TOPIC, payload)

            if result.rc == mqtt.MQTT_ERR_SUCCESS:
                print(f"Published: {payload}")
            else:
                print(f"Failed to publish message. Error code: {result.rc}")

            time.sleep(PUBLISH_INTERVAL)
    except KeyboardInterrupt:
        print("Stopping system monitor publisher.")
    finally:
        client.loop_stop()
        client.disconnect()


if __name__ == "__main__":
    main()
