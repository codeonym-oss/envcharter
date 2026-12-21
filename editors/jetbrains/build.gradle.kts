import org.jetbrains.intellij.platform.gradle.TestFrameworkType
import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    kotlin("jvm") version "2.4.21"
    id("org.jetbrains.intellij.platform") version "2.20.1"
}

repositories {
    mavenCentral()
    intellijPlatform { defaultRepositories() }
}

dependencies {
    intellijPlatform {
        // -PideaHome=/opt/pycharm builds against an installed IDE instead of downloading one.
        val home = providers.gradleProperty("ideaHome")
        if (home.isPresent) local(home.get()) else pycharm("2026.2")
        testFramework(TestFrameworkType.Platform)
    }
    testImplementation("junit:junit:4.13.2")
}

kotlin.compilerOptions.jvmTarget = JvmTarget.JVM_25
java {
    sourceCompatibility = JavaVersion.VERSION_25
    targetCompatibility = JavaVersion.VERSION_25
}

intellijPlatform {
    buildSearchableOptions = false
    pluginConfiguration {
        ideaVersion {
            sinceBuild = "262"
            untilBuild = provider { null }
        }
    }
    publishing.token = providers.environmentVariable("PUBLISH_TOKEN")
}

tasks.withType<org.jetbrains.intellij.platform.gradle.tasks.PrepareSandboxTask>().configureEach {
    // The programs `make binaries` builds, named envcharter-<os>-<arch>.
    from("../../dist/binaries") { into("${rootProject.name}/bin") }
}
