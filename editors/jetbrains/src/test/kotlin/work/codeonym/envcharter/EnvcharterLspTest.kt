package work.codeonym.envcharter

import com.intellij.openapi.fileEditor.FileEditorManager
import com.intellij.openapi.fileEditor.FileDocumentManager
import com.intellij.openapi.fileTypes.FileTypeManager
import com.intellij.openapi.util.io.FileUtil
import com.intellij.openapi.vfs.LocalFileSystem
import com.intellij.testFramework.HeavyPlatformTestCase
import com.intellij.testFramework.PlatformTestUtil
import com.intellij.testFramework.PsiTestUtil
import com.intellij.platform.lsp.api.LspClientManager
import com.intellij.platform.lsp.api.LspServerState
import org.eclipse.lsp4j.CodeLensParams
import org.eclipse.lsp4j.ExecuteCommandParams
import org.eclipse.lsp4j.HoverParams
import org.eclipse.lsp4j.Position
import java.io.File

/** Opens an env file in a real project and waits for the bundled server. */
class EnvcharterLspTest : HeavyPlatformTestCase() {
    fun testServerStartsForEnvFiles() {
        val root = File(project.basePath!!).also { it.mkdirs() }
        FileUtil.writeToFile(File(root, "app.spec.env"), "# @env rotatable=self len=9\nSECRET=<CHANGE_ME>\n")
        val env = File(root, "app.env").also { FileUtil.writeToFile(it, "SECRET=old-value\n") }
        val file = LocalFileSystem.getInstance().refreshAndFindFileByIoFile(env)!!
        PsiTestUtil.addContentRoot(module, file.parent) // the IDE starts servers for project files only
        FileEditorManager.getInstance(project).openFile(file, true)
        val manager = LspClientManager.getInstance(project)
        val clients = { manager.getClients(EnvcharterLspProvider::class.java) }
        try {
            PlatformTestUtil.waitWithEventsDispatching("the server did not start", {
                clients().any { it.state == LspServerState.Running }
            }, 30)
            val client = clients().single()
            val hover = client.sendRequestSync(5000) {
                it.textDocumentService.hover(HoverParams(client.getDocumentIdentifier(file), Position(0, 2)))
            }
            assertTrue("no rules in $hover", hover!!.contents.right.value.contains("exact length"))
            for (name in listOf("app.env.local", "app.env.staging", ".env.example")) {
                assertEquals(name, ".env file", FileTypeManager.getInstance().getFileTypeByFileName(name).name)
            }

            // What clicking "Rotate" above the key sends.
            val document = FileDocumentManager.getInstance().getDocument(file)!!
            val lens = client.sendRequestSync(5000) {
                it.textDocumentService.codeLens(CodeLensParams(client.getDocumentIdentifier(file)))
            }!!.single { it.command.title.contains("Rotate") }
            client.sendNotification {
                it.workspaceService.executeCommand(ExecuteCommandParams(lens.command.command, lens.command.arguments))
            }
            PlatformTestUtil.waitWithEventsDispatching("the secret was not rotated", {
                Regex("SECRET=[A-Za-z0-9]{9}\n").matches(document.text)
            }, 15)
        } finally {
            FileDocumentManager.getInstance().saveAllDocuments()
            FileEditorManager.getInstance(project).closeFile(file)
            manager.stopClients(EnvcharterLspProvider::class.java)
            PlatformTestUtil.waitWithEventsDispatching("the server did not stop", { clients().isEmpty() }, 30)
        }
    }
}
