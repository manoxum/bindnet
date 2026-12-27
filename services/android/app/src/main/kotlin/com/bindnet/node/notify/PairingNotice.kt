package com.bindnet.node.notify

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import com.bindnet.node.MainActivity
import com.bindnet.node.R
import com.bindnet.node.core.pairing.ComputerRequest

/** Pedido de emparelhamento de um computador, com a resposta na própria notificação. */
class PairingNotice(private val context: Context) {
    private val manager = context.getSystemService(NotificationManager::class.java).apply {
        createNotificationChannel(NotificationChannel(CHANNEL, "Pedidos de emparelhamento", NotificationManager.IMPORTANCE_HIGH))
    }

    fun show(request: ComputerRequest?) {
        if (request == null) return manager.cancel(ID)
        val count = request.offerServices.orEmpty().size
        val detail = "Liberta ${if (count == 1) "1 serviço" else "$count serviços"}. Identificação ${request.fingerprint.take(16)}…\n" +
            "Aceite só se foi você que pediu no computador."
        val open = PendingIntent.getActivity(context, 3, Intent(context, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE)
        val notification = Notification.Builder(context, CHANNEL)
            .setSmallIcon(R.drawable.ic_status)
            .setContentTitle("Emparelhar com ${request.nodeName.ifEmpty { "este computador" }}?")
            .setContentText(detail)
            .setStyle(Notification.BigTextStyle().bigText(detail))
            .setContentIntent(open)
            .addAction(action("Aceitar", NoticeReceiver.ACCEPT_PAIRING, request, unlocked = true))
            .addAction(action("Recusar", NoticeReceiver.DECLINE_PAIRING, request, unlocked = false))
            .setOnlyAlertOnce(true)
            .build()
        manager.notify(ID, notification)
    }

    /** unlocked: dar confiança a um computador exige o ecrã desbloqueado (Android 12+). */
    private fun action(label: String, name: String, request: ComputerRequest, unlocked: Boolean): Notification.Action {
        val intent = Intent(context, NoticeReceiver::class.java).setAction(name).setData(Uri.fromParts("bindnet-pairing", request.id, null))
        val pending = PendingIntent.getBroadcast(context, 0, intent, PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        val builder = Notification.Action.Builder(null, label, pending)
        if (unlocked && Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) builder.setAuthenticationRequired(true)
        return builder.build()
    }

    private companion object {
        const val ID = 4
        const val CHANNEL = "pairing"
    }
}
