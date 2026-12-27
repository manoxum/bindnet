package com.bindnet.node.control

import android.Manifest
import android.annotation.SuppressLint
import android.bluetooth.BluetoothManager
import android.content.Context
import android.content.pm.PackageManager
import android.os.Build
import com.bindnet.node.core.control.link.Wire
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.util.UUID

/** Serviço que o agente do computador publica (ver net/bluetooth.rs). */
private val SERVICE = UUID.fromString("b17d0e7a-6c1f-4a6e-9a57-2b9f5a1c8533")

/** A partir do Android 12 ligar por Bluetooth tem de ser autorizado. */
fun bluetoothAllowed(context: Context): Boolean =
    Build.VERSION.SDK_INT < Build.VERSION_CODES.S ||
        context.checkSelfPermission(Manifest.permission.BLUETOOTH_CONNECT) == PackageManager.PERMISSION_GRANTED

/** Canal Bluetooth sem emparelhar o aparelho: a segurança é o aperto de mão do acordo. */
@SuppressLint("MissingPermission")
fun bluetoothWire(context: Context, address: String): Wire {
    if (!bluetoothAllowed(context)) throw IOException("Bluetooth não autorizado")
    val adapter = context.getSystemService(BluetoothManager::class.java)?.adapter
    if (adapter == null || !adapter.isEnabled) throw IOException("Bluetooth desligado")
    val socket = adapter.getRemoteDevice(address).createInsecureRfcommSocketToServiceRecord(SERVICE)
    return object : Wire {
        override fun connect() = socket.connect()
        override val input: InputStream get() = socket.inputStream
        override val output: OutputStream get() = socket.outputStream

        /** O Android não dá prazo de leitura ao Bluetooth; o ControlLink vigia o silêncio. */
        override var timeoutMs = 0
        override fun close() = socket.close()
    }
}
