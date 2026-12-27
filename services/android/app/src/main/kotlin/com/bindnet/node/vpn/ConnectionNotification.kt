package com.bindnet.node.vpn

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import com.bindnet.node.BindnetApp
import com.bindnet.node.MainActivity
import com.bindnet.node.R
import com.bindnet.node.ui.vpn.countryName

/** Notificação fixa da ligação, com o estado da VPN do servidor. */
class ConnectionNotification(private val context: Context) {
    private val manager = context.getSystemService(NotificationManager::class.java).apply {
        createNotificationChannel(NotificationChannel(CHANNEL, "Ligação ao computador", NotificationManager.IMPORTANCE_LOW))
    }

    fun build(connection: Connection): Notification {
        val peer = (context.applicationContext as BindnetApp).node.current.value.pairing?.peerName ?: "Bindnet"
        val stop = PendingIntent.getService(context, 1, BindnetVpnService.stopIntent(context), PendingIntent.FLAG_IMMUTABLE)
        return Notification.Builder(context, CHANNEL)
            .setSmallIcon(R.drawable.ic_status)
            .setContentTitle("Ligado a $peer")
            .setContentText(text(connection))
            .setContentIntent(openApp(context))
            .addAction(Notification.Action.Builder(null, "Desligar", stop).build())
            .setOngoing(true)
            .setOnlyAlertOnce(true)
            .build()
    }

    fun update(connection: Connection) {
        if (connection.running) manager.notify(ID, build(connection))
    }

    private fun text(connection: Connection): String {
        val vpn = connection.vpn ?: return "Os serviços do computador abrem neste celular."
        return if (vpn.ready) "Internet pela VPN: ${countryName(vpn.country)}" else "VPN sem ligação: a internet está em pausa."
    }

    companion object {
        const val ID = 1
        private const val CHANNEL = "vpn"

        fun openApp(context: Context): PendingIntent =
            PendingIntent.getActivity(context, 0, Intent(context, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE)
    }
}
