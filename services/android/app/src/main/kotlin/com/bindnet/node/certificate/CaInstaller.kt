package com.bindnet.node.certificate

import android.content.ContentValues
import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.provider.MediaStore
import android.provider.Settings
import android.security.KeyChain
import com.bindnet.node.core.certificates.Certificates
import java.io.IOException
import java.security.KeyStore
import java.security.cert.X509Certificate

/**
 * Instala a AC do computador nas credenciais do utilizador, para o browser
 * aceitar os serviços dele (é a mesma AC que o hotspot dele usa). Desde o
 * Android 11 nenhuma app a pode instalar sozinha: guarda-se o ficheiro e
 * abrem-se as definições já na linha certa.
 */
class CaInstaller(private val context: Context) {
    val manual: Boolean get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.R

    fun installed(caPem: String): Boolean = runCatching {
        val certificate = Certificates.parse(caPem)
        val store = KeyStore.getInstance("AndroidCAStore").apply { load(null) }
        store.aliases().asSequence().filter { it.startsWith("user:") }
            .any { (store.getCertificate(it) as? X509Certificate) == certificate }
    }.getOrDefault(false)

    /** Prepara a instalação e devolve o ecrã do sistema a abrir. */
    fun prepare(caPem: String): Intent {
        if (!manual) {
            return KeyChain.createInstallIntent()
                .putExtra(KeyChain.EXTRA_CERTIFICATE, Certificates.parse(caPem).encoded)
                .putExtra(KeyChain.EXTRA_NAME, "Bindnet")
        }
        saveToDownloads(caPem)
        // Destaca a linha a tocar; onde esta chave não existir, é ignorada.
        val row = Bundle().apply { putString(ROW_KEY, CREDENTIALS_ROW) }
        return Intent(Settings.ACTION_SECURITY_SETTINGS).putExtra(ROW_KEY, CREDENTIALS_ROW).putExtra(ROW_ARGS, row)
    }

    private fun saveToDownloads(caPem: String) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) return
        val resolver = context.contentResolver
        val downloads = MediaStore.Downloads.EXTERNAL_CONTENT_URI
        // Substitui a cópia anterior deste app em vez de juntar «(1)», «(2)»…
        resolver.delete(downloads, "${MediaStore.MediaColumns.DISPLAY_NAME} = ?", arrayOf(FILE_NAME))
        val values = ContentValues().apply {
            put(MediaStore.MediaColumns.DISPLAY_NAME, FILE_NAME)
            put(MediaStore.MediaColumns.MIME_TYPE, "application/x-x509-ca-cert")
        }
        val uri = resolver.insert(downloads, values) ?: throw IOException("não foi possível guardar o certificado")
        resolver.openOutputStream(uri)?.use { it.write(caPem.toByteArray()) } ?: throw IOException("não foi possível guardar o certificado")
    }

    companion object {
        const val FILE_NAME = "bindnet-ca.crt"
        const val PATH = "Encriptação e credenciais → Instalar um certificado → Certificado de AC → $FILE_NAME"
        /** Destaca uma linha nas definições do Android. */
        const val ROW_KEY = ":settings:fragment_args_key"
        const val ROW_ARGS = ":settings:show_fragment_args"
        private const val CREDENTIALS_ROW = "encryption_and_credential"
    }
}
