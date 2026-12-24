apt_install openjdk-17-jdk-headless unzip
fetch https://github.com/JetBrains/kotlin/releases/download/v2.5.0/kotlin-compiler-2.5.0.zip \
    eed3e0c994d7588d27f74e80c5623a97118006d78ed2c5bb756af97903815a27 /tmp/kotlin.zip
unzip -q /tmp/kotlin.zip -d /opt
rm /tmp/kotlin.zip
