import pika
import uuid
import json
import threading

class RabbitMQClient:
    def __init__(self):
        self.connection = pika.BlockingConnection(pika.ConnectionParameters('localhost'))
        self.channel = self.connection.channel()

        # Declare the necessary queues
        self.channel.queue_declare(queue='text_queue')
        self.channel.queue_declare(queue='meanings_queue')

    def send_message(self, message, callback):
        correlation_id = str(uuid.uuid4())

        # Publish the message to the `text_queue`
        self.channel.basic_publish(
            exchange='',
            routing_key='text_queue',
            properties=pika.BasicProperties(
                correlation_id=correlation_id,
            ),
            body=message,
        )

        # Start a thread to listen for responses in `meanings_queue`
        def listen_for_response():
            for method, properties, body in self.channel.consume(queue='meanings_queue', auto_ack=True):
                try:
                    # Deserialize the response
                    response = json.loads(body)

                    # Check if the correlation ID matches the current request
                    if response.get("correlation_id") == correlation_id:
                        callback(response.get("results"))
                        break
                except Exception as e:
                    callback(f"Error: {str(e)}")
                    break

        threading.Thread(target=listen_for_response, daemon=True).start()
