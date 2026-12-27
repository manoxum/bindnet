package com.bindnet.node.core.peer

import com.bindnet.node.core.DEFAULT_DISCOVER_PORT
import com.bindnet.node.core.pairing.DiscoverInfo
import com.bindnet.node.core.pairing.ProtocolJson
import com.bindnet.node.core.tunnel.Ipv4
import com.bindnet.node.core.tunnel.readNBytesCompat
import java.net.HttpURLConnection
import java.net.Inet4Address
import java.net.URL
import java.util.concurrent.Callable
import java.util.concurrent.Executors

data class FoundPeer(val address: String, val info: DiscoverInfo)

/** Procura Bindnets na rede local, como a busca do painel (?scan=1). */
object LanScanner {
    private const val PARALLEL = 48
    private const val TIMEOUT_MS = 900

    /** Endereços a testar: a rede do celular, no máximo o /24 onde ele está. */
    fun candidates(own: Inet4Address, prefixLength: Int): List<String> {
        val base = own.address.fold(0) { sum, byte -> (sum shl 8) or (byte.toInt() and 0xff) }
        val mask = -1 shl (32 - prefixLength.coerceIn(24, 30))
        val network = base and mask
        return (network + 1 until (network or mask.inv())).filter { it != base }.map(Ipv4::format)
    }

    fun scan(hosts: List<String>, port: Int = DEFAULT_DISCOVER_PORT, open: (URL) -> HttpURLConnection = { it.openConnection() as HttpURLConnection }): List<FoundPeer> {
        val pool = Executors.newFixedThreadPool(PARALLEL)
        try {
            val tasks = hosts.distinct().map { host -> Callable { probe(host, port, open) } }
            return pool.invokeAll(tasks).mapNotNull { runCatching { it.get() }.getOrNull() }.distinctBy { it.info.fingerprint }
        } finally {
            pool.shutdownNow()
        }
    }

    private fun probe(host: String, port: Int, open: (URL) -> HttpURLConnection): FoundPeer? {
        val connection = open(URL("http://$host:$port/discover/info?scan=1"))
        connection.connectTimeout = TIMEOUT_MS
        connection.readTimeout = TIMEOUT_MS * 2
        connection.instanceFollowRedirects = false
        try {
            if (connection.responseCode != 200) return null
            val body = connection.inputStream.use { it.readNBytesCompat(64 * 1024) }
            val info = ProtocolJson.decodeFromString<DiscoverInfo>(String(body, Charsets.UTF_8))
            return if (info.fingerprint.isEmpty()) null else FoundPeer("$host:$port", info)
        } finally {
            connection.disconnect()
        }
    }
}
