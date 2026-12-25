# BouncyCastle só é usado para montar certificados; o resto é opcional.
-dontwarn javax.naming.**
# O zxing-cpp também sabe ler imagens da CameraX, que o app não usa.
-dontwarn androidx.camera.**
# Mensagens de erro do app usam nomes de classe em registos: manter linhas.
-keepattributes SourceFile,LineNumberTable
