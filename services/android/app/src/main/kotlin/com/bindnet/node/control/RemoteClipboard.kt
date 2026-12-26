package com.bindnet.node.control

import android.app.Application
import android.content.ClipData
import android.content.ClipboardManager
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.widget.Toast
import com.bindnet.node.core.control.Frame

/**
 * Área de transferência, só a pedido: o que se copia no computador nunca entra sozinho
 * no celular (pode ser uma palavra-passe), nem o contrário.
 */
class RemoteClipboard(private val context: Application, private val send: (Frame) -> Boolean) {
    private val main = Handler(Looper.getMainLooper())
    private val manager = context.getSystemService(ClipboardManager::class.java)
    @Volatile private var askedAt = 0L

    fun push() {
        val text = manager.primaryClip?.takeIf { it.itemCount > 0 }?.getItemAt(0)?.coerceToText(context)?.toString().orEmpty()
        val data = text.toByteArray()
        when {
            data.isEmpty() -> say("Não há texto copiado neste celular.")
            data.size > Frame.MAX_CLIPBOARD -> say("O texto copiado é grande demais (máximo 1 MB).")
            send(Frame(Frame.CLIPBOARD, data)) -> say("Texto enviado: cole-o no computador.")
            else -> say("Sem ligação ao computador.")
        }
    }

    fun pull() {
        val now = SystemClock.elapsedRealtime()
        askedAt = now
        if (!send(Frame(Frame.CLIPBOARD_REQUEST))) return say("Sem ligação ao computador.")
        main.postDelayed({
            if (askedAt == now) {
                askedAt = 0
                say("O computador não enviou texto.")
            }
        }, WAIT_MS)
    }

    /** Chamado na thread do canal. */
    fun received(frame: Frame) {
        if (askedAt == 0L || frame.data.size > Frame.MAX_CLIPBOARD) return
        askedAt = 0
        val text = String(frame.data)
        main.post {
            if (text.isEmpty()) return@post say("Não há texto copiado no computador.")
            // Um texto enorme pode não caber na transação do Android.
            val copied = runCatching { manager.setPrimaryClip(ClipData.newPlainText("Bindnet", text)) }.isSuccess
            say(if (copied) "Texto do computador copiado." else "O texto do computador é grande demais para este celular.")
        }
    }

    private fun say(text: String) = Toast.makeText(context, text, Toast.LENGTH_SHORT).show()

    private companion object {
        const val WAIT_MS = 5_000L
    }
}
