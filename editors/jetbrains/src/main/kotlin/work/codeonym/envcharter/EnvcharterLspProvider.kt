package work.codeonym.envcharter

import com.intellij.execution.ExecutionException
import com.intellij.execution.configurations.GeneralCommandLine
import com.intellij.execution.configurations.PathEnvironmentVariableUtil
import com.intellij.ide.plugins.PluginManagerCore
import com.intellij.openapi.extensions.PluginId
import com.intellij.openapi.project.Project
import com.intellij.openapi.util.SystemInfo
import com.intellij.openapi.vfs.VirtualFile
import com.intellij.platform.lsp.api.LspIntegrationProvider
import com.intellij.platform.lsp.api.ProjectWideLspClientDescriptor
import com.intellij.platform.lsp.api.customization.LspCustomization
import com.intellij.platform.lsp.api.customization.LspSemanticTokensSupport
import com.intellij.psi.PsiFile
import com.intellij.util.system.CpuArch
import java.io.File

internal class EnvcharterLspProvider : LspIntegrationProvider {
    override fun fileOpened(project: Project, file: VirtualFile, clientStarter: LspIntegrationProvider.LspClientStarter) {
        if (isEnvFile(file)) clientStarter.ensureClientStarted(EnvcharterDescriptor(project))
    }
}

// The server decides which of these names are env files; .env.bak, for one, is not.
private fun isEnvFile(file: VirtualFile) =
    file.isInLocalFileSystem && (file.name.endsWith(".env") || file.fileType.name == ".env file")

private class EnvcharterDescriptor(project: Project) : ProjectWideLspClientDescriptor(project, "envcharter") {
    override fun isSupportedFile(file: VirtualFile) = isEnvFile(file)

    override fun createCommandLine() = GeneralCommandLine(server().path, "lsp")

    // The .env files plugin colors keys and values; the server adds the directives.
    override val lspCustomization = object : LspCustomization() {
        override val semanticTokensCustomizer = object : LspSemanticTokensSupport() {
            override fun shouldAskServerForSemanticTokens(psiFile: PsiFile) = true
        }
    }
}

/** The bundled program for this machine, else the one on PATH. */
private fun server(): File {
    val os = if (SystemInfo.isWindows) "windows" else if (SystemInfo.isMac) "darwin" else "linux"
    val arch = if (CpuArch.isArm64()) "arm64" else "amd64"
    val suffix = if (SystemInfo.isWindows) ".exe" else ""
    val plugin = PluginManagerCore.getPlugin(PluginId.getId("work.codeonym.envcharter"))
    val bundled = plugin?.pluginPath?.resolve("bin/envcharter-$os-$arch$suffix")?.toFile()
    if (bundled != null && bundled.isFile) {
        // Installing from a zip drops the executable bit.
        if (!bundled.canExecute()) bundled.setExecutable(true)
        return bundled
    }
    return PathEnvironmentVariableUtil.findInPath("envcharter$suffix")
        ?: throw ExecutionException("This build has no envcharter program for $os-$arch, and there is none on PATH")
}
