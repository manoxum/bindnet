plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.android)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
}

// A versão do app é a do Bindnet (ficheiro VERSION, vMAJOR.MINOR.PATCH.BUILD).
val bindnetVersion = rootDir.resolve("../../VERSION").readText().trim().removePrefix("v")
val versionParts = bindnetVersion.split(".").map { it.toInt() }

android {
    namespace = "com.bindnet.node"
    compileSdk = 36
    buildToolsVersion = "36.0.0"

    defaultConfig {
        applicationId = "com.bindnet.node"
        minSdk = 26
        targetSdk = 36
        versionName = bindnetVersion
        versionCode = versionParts.fold(0) { code, part -> code * 100 + part }.coerceAtLeast(1)
    }
    signingConfigs {
        // Sem BINDNET_KEYSTORE assina com a chave de desenvolvimento (ver release.sh).
        System.getenv("BINDNET_KEYSTORE")?.let { path ->
            create("release") {
                storeFile = file(path)
                storePassword = System.getenv("BINDNET_KEYSTORE_PASSWORD")
                keyAlias = System.getenv("BINDNET_KEY_ALIAS")
                keyPassword = System.getenv("BINDNET_KEY_PASSWORD")
            }
        }
    }
    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            signingConfig = signingConfigs.findByName("release") ?: signingConfigs.getByName("debug")
        }
    }
    buildFeatures { compose = true }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    packaging { resources.excludes += setOf("META-INF/versions/**", "META-INF/*.SF", "META-INF/*.DSA", "META-INF/*.RSA", "META-INF/LICENSE*", "META-INF/NOTICE*") }
}

kotlin {
    compilerOptions { jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17) }
}

dependencies {
    implementation(project(":core"))
    implementation(platform(libs.compose.bom))
    implementation(libs.compose.material3)
    implementation(libs.activity.compose)
    implementation(libs.lifecycle.viewmodel)
    implementation(libs.lifecycle.runtime)
    implementation(libs.zxing.embedded)
    // Só se lê de bitmaps: a câmara é a do zxing-embedded, não a CameraX.
    implementation(libs.zxing.cpp) { exclude(group = "androidx.camera") }
}
