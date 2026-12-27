package com.bindnet.node.vpn

import com.bindnet.node.core.certificates.LocalTls
import com.bindnet.node.core.certificates.certificate
import com.bindnet.node.core.proxy.LocalProxy
import com.bindnet.node.core.tunnel.DnsForwarder
import com.bindnet.node.core.tunnel.DnsResponder
import com.bindnet.node.core.tunnel.NameTable
import com.bindnet.node.core.tunnel.TunEngine
import com.bindnet.node.core.tunnel.TunnelledDns
import com.bindnet.node.core.tunnel.VirtualNetwork
import com.bindnet.node.core.vpn.ServerVpn
import com.bindnet.node.core.vpn.Traffic
import com.bindnet.node.core.vpn.VpnStatus
import com.bindnet.node.state.NodeRepository
import com.bindnet.node.state.certificate
import java.net.InetAddress
import java.net.ServerSocket
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

/** Junta as peças do core sobre um túnel já aberto e sincroniza os serviços. */
class Tunnel(
    private val node: NodeRepository,
    private val device: TunDevice,
    val serverVpn: Boolean,
    private val onSync: () -> Unit,
    private val onVpnStatus: (VpnStatus) -> Unit,
    private val onStopped: (Tunnel) -> Unit,
) : AutoCloseable {
    val traffic = Traffic()
    private val pool = Executors.newCachedThreadPool()
    private val timer = Executors.newSingleThreadScheduledExecutor()
    private val names = NameTable()
    private val dialer = node.dialer
    private val dns = DnsResponder(names, ::offers, DnsForwarder(if (serverVpn) TunnelledDns else node.network)::forward)
    private val server = ServerSocket(0, 128, InetAddress.getByName(VirtualNetwork.LOCAL))
    private val vpn = if (serverVpn) ServerVpn(dialer, { pairing }, traffic, device::write, onVpnStatus) else null
    private val engine = TunEngine(device, dns, server.localPort, vpn?.let { it::send })
    private val proxy = LocalProxy(server, pool, names, LocalTls(node::certificate), dialer, dns, { pairing }, engine::flowOf, traffic)
    private val networkWatch = node.network.onChange {
        dialer.reset()
        vpn?.reconnect()
        runCatching { timer.schedule(node::sync, 2, TimeUnit.SECONDS) }
    }

    private val pairing get() = node.current.value.pairing

    fun start() {
        thread(name = "bindnet-proxy") { proxy.run() }
        vpn?.let { thread(name = "bindnet-vpn") { it.run() } }
        thread(name = "bindnet-tun") {
            runCatching { engine.run() }
            device.release()
            onStopped(this)
        }
        timer.scheduleWithFixedDelay(node::sync, 0, SYNC_SECONDS, TimeUnit.SECONDS)
        // Mais frequente: é o que faz as notificações chegarem depressa.
        timer.scheduleWithFixedDelay({ runCatching(onSync) }, 2, FILES_SECONDS, TimeUnit.SECONDS)
    }

    private fun offers(name: String): Boolean = pairing?.let { it.usable() && it.offers(name) } == true

    override fun close() {
        networkWatch.close()
        timer.shutdownNow()
        vpn?.close()
        runCatching { server.close() }
        pool.shutdownNow()
        device.close()
    }

    private companion object {
        const val SYNC_SECONDS = 60L
        const val FILES_SECONDS = 10L
    }
}
