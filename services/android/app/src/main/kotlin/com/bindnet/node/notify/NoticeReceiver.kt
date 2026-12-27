package com.bindnet.node.notify

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.VpnService
import android.os.Handler
import android.os.Looper
import android.util.Log
import android.widget.Toast
import com.bindnet.node.BindnetApp
import com.bindnet.node.core.files.PhoneFile
import com.bindnet.node.core.pairing.ProtocolJson
import com.bindnet.node.core.pairing.accept
import com.bindnet.node.vpn.BindnetVpnService
import kotlin.concurrent.thread

/** Os botões das notificações: responde sem abrir o app. */
class NoticeReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        val app = context.applicationContext as BindnetApp
        val pending = goAsync()
        // Abrir o Keystore e falar com o computador: fora da thread principal.
        thread {
            try {
                handle(app, intent)
            } catch (error: Exception) {
                Log.w("bindnet", "[android] falha ao responder pela notificação", error)
                say(app, error.message ?: "Não foi possível concluir.")
            } finally {
                pending.finish()
            }
        }
    }

    private fun handle(app: BindnetApp, intent: Intent) {
        when (intent.action) {
            ACCEPT_FILE -> file(intent)?.let(app.files::accept)
            REFUSE_FILE -> file(intent)?.let { app.files.refuse(it.id) }
            ACCEPT_PAIRING, DECLINE_PAIRING -> pairing(app, intent)
        }
    }

    private fun pairing(app: BindnetApp, intent: Intent) {
        val node = app.node
        val request = node.incoming.value?.takeIf { it.id == intent.data?.schemeSpecificPart }
        if (request == null) {
            // O app foi fechado entretanto: o pedido já não existe aqui.
            PairingNotice(app).show(null)
            throw IllegalStateException("O pedido expirou. Peça de novo no computador.")
        }
        node.incoming.value = null
        if (intent.action == DECLINE_PAIRING) return node.declineIncoming(request)
        node.acceptIncoming(request)
        // Sem a permissão de VPN já dada, só o app a pode pedir.
        if (VpnService.prepare(app) == null) BindnetVpnService.start(app)
        else say(app, "Emparelhado. Abra o Bindnet para ligar.")
    }

    private fun say(context: Context, text: String) {
        Handler(Looper.getMainLooper()).post { Toast.makeText(context, text, Toast.LENGTH_LONG).show() }
    }

    private fun file(intent: Intent): PhoneFile? =
        intent.getStringExtra(FILE)?.let { ProtocolJson.decodeFromString<PhoneFile>(it) }

    companion object {
        const val ACCEPT_FILE = "com.bindnet.node.ACCEPT_FILE"
        const val REFUSE_FILE = "com.bindnet.node.REFUSE_FILE"
        const val ACCEPT_PAIRING = "com.bindnet.node.ACCEPT_PAIRING"
        const val DECLINE_PAIRING = "com.bindnet.node.DECLINE_PAIRING"
        const val FILE = "file"
    }
}
