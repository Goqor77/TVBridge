Run Go/Java UDP interoperability tests on a JDK 17 + Go development system:

```
cd host
TVB_VECTOR=/tmp/tvb-udp-vector go test ./...
cd ..
javac -d /tmp/tvb-check android/app/src/main/java/com/tvbridge/client/UdpFrames.java tests/UdpCheck.java
java -cp /tmp/tvb-check com.tvbridge.client.UdpCheck /tmp/tvb-udp-vector
```
The vector is synthetic and does not constitute a real Android playback test.

## Audio Engine 0.5.2

From `host`, run `go test -run 'TestOggContinuation|TestOpusLiveFFmpeg' -v`. FFmpeg/libopus must be on PATH for the live synthetic capture test. From the project root run `javac -d /tmp/tvb-audio android/app/src/main/java/com/tvbridge/client/AudioPackets.java tests/AudioPacketsCheck.java` then `java -cp /tmp/tvb-audio com.tvbridge.client.AudioPacketsCheck`. No Android device playback test is implied.

Controller Studio: `javac -d /tmp/tvb-pads android/app/src/main/java/com/tvbridge/client/ControllerStudio.java tests/ControllerStudioCheck.java && java -cp /tmp/tvb-pads com.tvbridge.client.ControllerStudioCheck`. Host: `cd host && go test ./...`. Windows driver/hardware test is separate.

Smart Engine: `javac -d /tmp/tvb-smart-rate android/app/src/main/java/com/tvbridge/client/SmartBitrate.java tests/SmartBitrateCheck.java && java -cp /tmp/tvb-smart-rate com.tvbridge.client.SmartBitrateCheck`. Synthetic timing/quality samples, not a physical playback test.

Remote Engine: `cd host && go test -run TestDirect -v`. Real TLS loopback with JVM; rejects incorrect certificate and key, tests Instant Input and restricted endpoints. No real WAN or Android SDK testing.

Virtual Display Pro: `javac -d /tmp/tvb-display android/app/src/main/java/com/tvbridge/client/{VideoModes,DisplayProfile}.java tests/DisplayProfileCheck.java && java -cp /tmp/tvb-display com.tvbridge.client.DisplayProfileCheck`. Test covers size/refresh/decoder fallback, not device performance.

Controller Pro: `javac -d /tmp/tvb-pro android/app/src/main/java/com/tvbridge/client/{ControllerStudio,ControllerProfile}.java tests/{ControllerStudioCheck,ControllerProCheck}.java` then `java -cp /tmp/tvb-pro com.tvbridge.client.ControllerProCheck`. Host: `cd host && go test ./...`. DS4 report tests use synthetic inputs; no ViGEm or physical-device verification.

System Integration: `cd host && go test -run "TestRemotePower|TestSessionActive" -v`. Uses simulated OS execution, never shuts down the test computer. Windows UI, OS power management and Android device tests are manual.
