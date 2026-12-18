plugins {
    id("com.android.application")
}

android {
    namespace = "dev.cinedeck.os"
    compileSdk = 36

    defaultConfig {
        applicationId = "dev.cinedeck.os"
        minSdk = 26
        targetSdk = 36
        versionCode = 1
        versionName = "1.0.0"
    }

    bundle.language.enableSplit = false

    packaging {
        resources {
            excludes += setOf(
                "kotlin/**",
                "**/*.kotlin_builtins",
                "META-INF/*.kotlin_module",
                "META-INF/*.version",
                "DebugProbesKt.bin"
            )
        }
    }

    dependenciesInfo {
        includeInApk = false
        includeInBundle = false
    }

    buildTypes {
        release {
            vcsInfo.include = false
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
            signingConfig = signingConfigs.getByName("debug")
        }
    }
}
