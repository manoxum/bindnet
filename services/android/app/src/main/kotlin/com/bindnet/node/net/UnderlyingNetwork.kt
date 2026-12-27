package com.bindnet.node.net

import android.content.Context
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.provider.Settings
import com.bindnet.node.certificate.all
import com.bindnet.node.core.peer.LanScanner
import com.bindnet.node.core.tunnel.OutsideNetwork
import java.net.DatagramSocket
import java.net.Inet4Address
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.NetworkInterface
import java.net.Socket
import java.net.SocketAddress
import java.net.UnknownHostException
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArraySet
import javax.net.SocketFactory

/**
 * Redes reais do celular (Wi-Fi, móvel), por baixo da VPN. Os sockets daqui
 * nunca entram no túnel e saem pela rede onde o destino está: o hotspot do
 * computador pode não ter internet e o Android preferir a rede móvel.
 */
class UnderlyingNetwork(private val context: Context) : OutsideNetwork {
    private class Tracked(@Volatile var link: LinkProperties?, @Volatile var capabilities: NetworkCapabilities?)

    private val manager = context.getSystemService(ConnectivityManager::class.java)
    private val networks = ConcurrentHashMap<Network, Tracked>()
    private val listeners = CopyOnWriteArraySet<() -> Unit>()

    /** Com a VPN ligada, tira o socket do túnel. */
    @Volatile var protectTcp: (Socket) -> Boolean = { true }
    @Volatile var protectUdp: (DatagramSocket) -> Boolean = { true }

    init {
        val request = NetworkRequest.Builder()
            .addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
            .addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)
            .build()
        manager.registerNetworkCallback(request, object : ConnectivityManager.NetworkCallback() {
            override fun onCapabilitiesChanged(network: Network, capabilities: NetworkCapabilities) {
                tracked(network).capabilities = capabilities
            }

            override fun onLinkPropertiesChanged(network: Network, link: LinkProperties) {
                tracked(network).link = link
                listeners.forEach { it() }
            }

            override fun onLost(network: Network) {
                networks.remove(network)
                listeners.forEach { it() }
            }
        })
    }

    /** Sockets do cliente HTTP: ligam sempre por fora do túnel. */
    val sockets: SocketFactory = object : SocketFactory() {
        override fun createSocket(): Socket = object : Socket() {
            override fun connect(endpoint: SocketAddress, timeout: Int) {
                (endpoint as? InetSocketAddress)?.address?.let { prepare(this, it) }
                super.connect(endpoint, timeout)
            }
        }

        override fun createSocket(host: String, port: Int) = createSocket(InetAddress.getByName(host), port)
        override fun createSocket(host: String, port: Int, local: InetAddress, localPort: Int) = createSocket(host, port)
        override fun createSocket(host: InetAddress, port: Int): Socket = createSocket().apply { connect(InetSocketAddress(host, port), 0) }
        override fun createSocket(host: InetAddress, port: Int, local: InetAddress, localPort: Int) = createSocket(host, port)
    }

    fun onChange(listener: () -> Unit): AutoCloseable {
        listeners += listener
        return AutoCloseable { listeners -= listener }
    }

    override fun tcpSocket(destination: InetAddress): Socket = Socket().also { prepare(it, destination) }

    private fun prepare(socket: Socket, destination: InetAddress) {
        socket.bind(InetSocketAddress(0)) // cria o descritor, exigido por protect e bindSocket
        protectTcp(socket)
        // Um computador ligado à partilha de internet deste celular não está em nenhuma rede do Android.
        if (sharedHere(destination)) return
        networkFor(destination)?.let { runCatching { it.bindSocket(socket) } }
    }

    override fun udpSocket(destination: InetAddress): DatagramSocket = DatagramSocket().also { socket ->
        protectUdp(socket)
        networkFor(destination)?.let { runCatching { it.bindSocket(socket) } }
    }

    override fun dnsServers(): List<InetAddress> = best()?.let { link(it) }?.dnsServers.orEmpty()

    override fun resolve(host: String): List<InetAddress> {
        val network = best() ?: throw UnknownHostException("sem rede")
        return network.getAllByName(host).toList()
    }

    /** Hosts a testar na busca: as redes locais (Wi-Fi, Ethernet) do celular. */
    fun scanCandidates(): List<String> = networks.keys.filter(::isLocal).flatMap { network ->
        link(network)?.linkAddresses.orEmpty().flatMap { address ->
            (address.address as? Inet4Address)?.let { LanScanner.candidates(it, address.prefixLength) }.orEmpty()
        }
    }.distinct()

    /** O destino está numa rede que este celular partilha (USB ou hotspot próprio). */
    private fun sharedHere(destination: InetAddress): Boolean = runCatching {
        val joined = networks.values.mapNotNullTo(mutableSetOf()) { it.link?.interfaceName }
        NetworkInterface.getNetworkInterfaces().asSequence()
            .filter { it.isUp && !it.isLoopback && !it.isPointToPoint && it.name !in joined }
            .any { face -> face.interfaceAddresses.any { sameSubnet(it.address, destination, it.networkPrefixLength.toInt()) } }
    }.getOrDefault(false)

    private fun sameSubnet(local: InetAddress, other: InetAddress, prefix: Int): Boolean {
        val a = local.address
        val b = other.address
        return prefix > 0 && a.size == b.size && !local.isLinkLocalAddress &&
            (0 until prefix).all { bit -> (a[bit / 8].toInt() xor b[bit / 8].toInt()) shr (7 - bit % 8) and 1 == 0 }
    }

    /** Abre a ligação pela rede local onde o endereço está. */
    fun networkFor(destination: InetAddress): Network? =
        networks.keys.firstOrNull { network -> link(network)?.routes.orEmpty().any { !it.isDefaultRoute && it.matches(destination) } } ?: best()

    /** «DNS privado» com servidor fixo ignora o DNS da VPN: os nomes não resolvem. */
    fun privateDnsForced(): Boolean = Settings.Global.getString(context.contentResolver, "private_dns_mode") == "hostname"

    private fun best(): Network? = networks.keys.maxByOrNull { network ->
        val capabilities = networks[network]?.capabilities
        val validated = capabilities?.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED) == true
        (if (validated) 2 else 0) + (if (isLocal(network)) 1 else 0)
    }

    private fun isLocal(network: Network): Boolean = networks[network]?.capabilities?.let {
        it.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) || it.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET)
    } == true

    private fun link(network: Network): LinkProperties? = networks[network]?.link

    private fun tracked(network: Network): Tracked = networks.getOrPut(network) { Tracked(null, null) }
}
