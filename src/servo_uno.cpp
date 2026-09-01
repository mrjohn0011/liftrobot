// Drives a single camera-pan servo from angle commands sent over USB
// serial by mock_robot (see backend/cmd/mock_robot/main.go's -servo-port
// flag). Protocol: an ASCII integer 0-180 followed by '\n'.
#include <Arduino.h>
#include <Servo.h>

const int SERVO_PIN = 9;

Servo camServo;

void setup() {
  Serial.begin(9600);
  camServo.attach(SERVO_PIN);
  camServo.write(90);
}

void loop() {
  if (Serial.available()) {
    int angle = Serial.parseInt();
    while (Serial.available() && (Serial.peek() == '\n' || Serial.peek() == '\r')) {
      Serial.read();
    }
    if (angle >= 0 && angle <= 180) {
      camServo.write(angle);
    }
  }
}
