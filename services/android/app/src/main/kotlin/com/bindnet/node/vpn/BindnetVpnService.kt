package com.bindnet.node.vpn

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.VpnService
import android.os.Build
import android.system.OsConstants
import android.util.Log
import com.bindnet.node.BindnetApp
import com.bindnet.node.MainActivity
import com.bindnet.node.R
import com.bindnet.node.core.Ipv4
import com.bindnet.node.core.Traffic
import com.bindnet.node.core.VirtualNetwork
import com.bindnet.node.core.VpnStatus
import kotlin.concurrent.thread
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update

/** O que o app mostra da ligação; vpn só existe com a VPN do servidor ligada. */
data class Connection(
    val running: Boolean = false,
    val since: Long = 0,
    val vpn: VpnStatus? = null,
    val traffic: Traffic? = null,
)

/**
 * VPN local. Sempre: o DNS e a rede virtual dos nomes do computador. Com a VPN
 * do servidor: também toda a internet, que só sai pelo canal até ele.
 */
class BindnetVpnService : VpnService() {
    private val node by lazy { (application as BindnetApp).node }
    private val notification by lazy { ConnectionNotification(this) }
    private var tunnel: Tunnel? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_STOP) {
            thread { node.setWanted(false) }
            shutdown()
            return START_NOT_STICKY
        }
        showForeground()
        val state = node.current.value
        if (tunnel?.serverVpn != state.serverVpn) {
            val opened = state.pairing?.usable() == true && runCatching { open(state.serverVpn) }
                .onFailure { Log.e("bindnet", "[android] falha ao abrir o túnel", it) }.getOrDefault(false)
            if (!opened) {
                shutdown()
                return START_NOT_STICKY
            }
        }
        return START_STICKY
    }

    /** Abre o túnel; o anterior só fecha depois, para nada sair por fora na troca. */
    private fun open(serverVpn: Boolean): Boolean {
        val builder = Builder()
            .setSession(getString(R.string.app_name))
            .addAddress(VirtualNetwork.LOCAL, 32)
            .addRoute(VirtualNetwork.NETWORK, VirtualNetwork.PREFIX)
            .addDnsServer(VirtualNetwork.DNS)
            .setMtu(if (serverVpn) VPN_MTU else LOCAL_MTU)
            .setConfigureIntent(ConnectionNotification.openApp(this))
        if (serverVpn) {
            // Sem rota nem allowFamily, o Android bloqueia o IPv6: não foge à VPN.
            VirtualNetwork.internetRoutes().forEach { (address, prefix) -> builder.addRoute(Ipv4.format(address), prefix) }
        } else {
            builder.allowFamily(OsConstants.AF_INET6)
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) builder.setMetered(false)
        val descriptor = builder.establish() ?: return false // permissão retirada
        node.network.protectTcp = { protect(it) }
        node.network.protectUdp = { protect(it) }
        val device = TunDevice(descriptor)
        val opened = try {
            Tunnel(node, device, serverVpn, { (application as BindnetApp).files.refresh(announce = true) }, ::showVpn, ::stopped)
        } catch (error: Exception) {
            device.release()
            throw error
        }
        val previous = tunnel
        tunnel = opened
        previous?.close()
        val since = if (state.value.running) state.value.since else System.currentTimeMillis()
        state.value = Connection(true, since, if (serverVpn) VpnStatus() else null, opened.traffic)
        opened.start()
        notification.update(state.value)
        return true
    }

    private fun showVpn(status: VpnStatus) {
        state.update { if (it.vpn == null) it else it.copy(vpn = status) }
        notification.update(state.value)
    }

    private fun stopped(which: Tunnel) {
        if (tunnel === which) state.value = Connection()
    }

    private fun shutdown() {
        tunnel?.close()
        tunnel = null
        node.network.protectTcp = { true }
        node.network.protectUdp = { true }
        state.value = Connection()
        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    override fun onRevoke() = shutdown()

    override fun onDestroy() {
        shutdown()
        super.onDestroy()
    }

    private fun showForeground() {
        val shown = notification.build(state.value)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startForeground(ConnectionNotification.ID, shown, ServiceInfo.FOREGROUND_SERVICE_TYPE_SYSTEM_EXEMPTED)
        } else {
            startForeground(ConnectionNotification.ID, shown)
        }
    }

    companion object {
        private const val ACTION_STOP = "com.bindnet.node.STOP"
        private const val LOCAL_MTU = 1500
        private const val VPN_MTU = 1400 // o mesmo do vpn-egress (mob0)

        private val state = MutableStateFlow(Connection())
        val connection: StateFlow<Connection> = state

        /** Liga, ou aplica a escolha atual (com ou sem VPN do servidor) se já estiver ligado. */
        fun start(context: Context) {
            context.startForegroundService(Intent(context, BindnetVpnService::class.java))
        }

        fun stop(context: Context) {
            if (state.value.running) context.startService(stopIntent(context))
        }

        fun stopIntent(context: Context): Intent = Intent(context, BindnetVpnService::class.java).setAction(ACTION_STOP)
    }
}
