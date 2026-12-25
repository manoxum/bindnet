package com.bindnet.node.vpn

import android.annotation.SuppressLint
import android.app.PendingIntent
import android.content.Intent
import android.net.VpnService
import android.os.Build
import android.service.quicksettings.Tile
import android.service.quicksettings.TileService
import com.bindnet.node.MainActivity

/** Botão nas definições rápidas: liga e desliga sem abrir o app. */
class ConnectionTile : TileService() {
    override fun onStartListening() = show(BindnetVpnService.connection.value.running)

    override fun onClick() {
        val running = BindnetVpnService.connection.value.running
        when {
            running -> BindnetVpnService.stop(this)
            VpnService.prepare(this) == null -> BindnetVpnService.start(this)
            else -> return openApp() // falta a permissão: o app pede-a
        }
        show(!running)
    }

    private fun show(running: Boolean) = qsTile?.run {
        state = if (running) Tile.STATE_ACTIVE else Tile.STATE_INACTIVE
        updateTile()
    } ?: Unit

    @SuppressLint("StartActivityAndCollapseDeprecated")
    private fun openApp() {
        val intent = Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startActivityAndCollapse(PendingIntent.getActivity(this, 0, intent, PendingIntent.FLAG_IMMUTABLE))
        } else {
            @Suppress("DEPRECATION") startActivityAndCollapse(intent)
        }
    }
}
