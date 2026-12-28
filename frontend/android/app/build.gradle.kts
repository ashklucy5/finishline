import java.util.Properties

plugins {
    id("com.android.application")
    id("kotlin-android")
    id("dev.flutter.flutter-gradle-plugin")
}

val releasePropertiesFile = rootProject.file("key.properties")

val releaseProperties = Properties()

if (releasePropertiesFile.isFile) {
    releasePropertiesFile.inputStream().use {
        releaseProperties.load(it)
    }
}

val requiredSigningProperties = listOf(
    "storeFile",
    "storePassword",
    "keyAlias",
    "keyPassword"
)

val releaseKeystore = releaseProperties
    .getProperty("storeFile")
    ?.takeIf { it.isNotBlank() }
    ?.let { rootProject.file(it) }

val releaseSigningReady =
    requiredSigningProperties.all {
        !releaseProperties.getProperty(it).isNullOrBlank()
    } && releaseKeystore?.isFile == true

android {
    namespace = "com.finishline.finishline"

    compileSdk = flutter.compileSdkVersion

    ndkVersion = "28.2.13676358"

    externalNativeBuild {
        cmake {
            path = file("src/main/cpp/CMakeLists.txt")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = JavaVersion.VERSION_17.toString()
    }

    defaultConfig {
        applicationId = "com.finishline.app"

        minSdk = flutter.minSdkVersion
        targetSdk = flutter.targetSdkVersion

        versionCode = flutter.versionCode
        versionName = flutter.versionName
    }

    signingConfigs {
        if (releaseSigningReady) {
            create("release") {
                storeFile = releaseKeystore

                storePassword =
                    releaseProperties.getProperty("storePassword")

                keyAlias =
                    releaseProperties.getProperty("keyAlias")

                keyPassword =
                    releaseProperties.getProperty("keyPassword")
            }
        }
    }

    buildTypes {
        release {
            signingConfig = signingConfigs.findByName("release")
        }
    }
}

val validateReleaseSigning = tasks.register(
    "validateFinishlineReleaseSigning"
) {
    doLast {
        if (!releaseSigningReady) {
            throw GradleException(
                "FINISHLINE release signing is not configured. " +
                    "Configure the local android/key.properties file."
            )
        }
    }
}

tasks.matching {
    it.name == "preReleaseBuild"
}.configureEach {
    dependsOn(validateReleaseSigning)
}

flutter {
    source = "../.."
}

dependencies {
    implementation("androidx.work:work-runtime:2.10.5")
}
