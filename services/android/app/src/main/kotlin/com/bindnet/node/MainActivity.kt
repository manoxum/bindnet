package com.bindnet.node

import android.Manifest
import android.app.Activity
import android.app.ActivityManager
import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.ActivityResultLauncher
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.activity.viewModels
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import com.bindnet.node.control.ControlActivity
import com.bindnet.node.certificate.CertificateAssistant
import com.bindnet.node.core.PortalCode
import com.bindnet.node.ui.BindnetTheme
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.NodeScreen
import com.bindnet.node.ui.SplashScreen
import com.bindnet.node.vpn.BindnetVpnService
import com.journeyapps.barcodescanner.ScanContract
import com.journeyapps.barcodescanner.ScanOptions
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : ComponentActivity() {
    private val model: NodeViewModel by viewModels()
    private var pendingService: String? = null

    private val scanner = registerForActivityResult(ScanContract()) { result -> result.contents?.let(model::openInvite) }

    private val voucherScanner = registerForActivityResult(ScanContract()) { result ->
        when (val code = result.contents?.let(PortalCode::parse)) {
            is PortalCode.DropBox -> open(Intent(Intent.ACTION_VIEW, Uri.parse(code.url)))
            else -> result.contents?.let(model::redeem)
        }
    }

    private val picker = registerForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) { model.sendFiles(it) }

    private val mediaPicker = registerForActivityResult(ActivityResultContracts.PickMultipleVisualMedia(MAX_MEDIA)) { model.sendFiles(it) }

    private val vpnPermission = registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        if (result.resultCode == Activity.RESULT_OK) BindnetVpnService.start(this)
        else model.say("Sem a permissão de VPN os nomes do computador não resolvem neste celular.")
    }

    // A VPN funciona sem notificações; o pedido só a torna visível na barra.
    private val notifications = registerForActivityResult(ActivityResultContracts.RequestPermission()) { connect() }

    // Pedida logo ao abrir: um celular por emparelhar também recebe pedidos.
    private val firstNotifications = registerForActivityResult(ActivityResultContracts.RequestPermission()) {}

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        val actions = NodeActions(
            scanQr = { scan(scanner, "Aponte para o QR em Bindnets → Parear celular") },
            scanVoucher = { scan(voucherScanner, "Aponte para o QR do voucher") },
            connect = ::requestConnect,
            disconnect = { BindnetVpnService.stop(this) },
            installCertificate = ::installCertificate,
            installByHand = ::installByHand,
            openService = ::openService,
            openPrivateDns = { open(Intent(Settings.ACTION_WIRELESS_SETTINGS)) },
            pickFiles = { picker.launch(arrayOf("*/*")) },
            pickMedia = { mediaPicker.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageAndVideo)) },
            shareFile = ::shareFile,
            openFile = { uri, type -> open(Intent(Intent.ACTION_VIEW).setDataAndType(uri, type).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)) },
        )
        if (savedInstanceState == null && Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            firstNotifications.launch(Manifest.permission.POST_NOTIFICATIONS)
        }
        var ready by mutableStateOf(false)
        setContent { BindnetTheme { if (ready) NodeScreen(model, actions) else SplashScreen() } }
        lifecycleScope.launch {
            // Abrir o Keystore e decifrar o estado demora: nunca na thread principal.
            withContext(Dispatchers.IO) { (application as BindnetApp).node }
            ready = true
            if (savedInstanceState == null) openLink(intent)
            launch {
                BindnetVpnService.connection.collect {
                    keepOutOfRecents(it.running)
                    if (it.running) pendingService?.let(::openService)
                }
            }
            repeatOnLifecycle(Lifecycle.State.STARTED) { model.follow() }
        }
    }

    /**
     * Ligado, o app não aparece nos recentes: há telefones (TCL) que forçam a paragem
     * de quem é limpo dali, e parado não recebe avisos até ser aberto.
     */
    private fun keepOutOfRecents(connected: Boolean) =
        getSystemService(ActivityManager::class.java).appTasks.forEach { it.setExcludeFromRecents(connected) }

    /** Um serviço só resolve com a ligação ligada: liga primeiro e abre a seguir. */
    private fun openService(name: String) {
        if (BindnetVpnService.connection.value.running) {
            pendingService = null
            open(Intent(Intent.ACTION_VIEW, Uri.parse("https://$name/")))
        } else {
            pendingService = name
            requestConnect()
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        openLink(intent)
    }

    private fun openLink(intent: Intent?) {
        // Reaberto pelos recentes traz o pedido antigo: não se repete.
        if (intent == null || intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY != 0) return
        // «Usar como monitor extra» no computador abre o app por adb.
        if (intent.getBooleanExtra("monitor", false)) startActivity(Intent(this, ControlActivity::class.java))
        when (intent.action) {
            Intent.ACTION_VIEW -> intent.dataString?.let(model::openInvite)
            Intent.ACTION_SEND, Intent.ACTION_SEND_MULTIPLE -> receiveShared(intent)
            SHOW_FILES -> model.showFiles(true)
        }
    }

    /** Um link vem sem EXTRA_STREAM, às vezes com uma miniatura no ClipData que não é para enviar. */
    private fun receiveShared(intent: Intent) {
        val text = intent.getStringExtra(Intent.EXTRA_TEXT).orEmpty()
        if (!intent.hasExtra(Intent.EXTRA_STREAM) && text.isNotBlank()) model.sendText(text) else model.sendFiles(sharedFiles(intent))
    }

    private fun shareFile(uri: Uri, type: String) {
        val send = Intent(Intent.ACTION_SEND).setType(type).putExtra(Intent.EXTRA_STREAM, uri).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        open(Intent.createChooser(send, null))
    }

    /** O Android põe no ClipData o que a outra app partilhou, com autorização de leitura. */
    private fun sharedFiles(intent: Intent): List<Uri> =
        intent.clipData?.let { clip -> List(clip.itemCount) { clip.getItemAt(it).uri } }.orEmpty().filterNotNull()

    private fun scan(reader: ActivityResultLauncher<ScanOptions>, prompt: String) = reader.launch(
        ScanOptions().setCaptureActivity(QrScannerActivity::class.java).setDesiredBarcodeFormats(ScanOptions.QR_CODE)
            .addExtra("TRY_HARDER", true).setBeepEnabled(false).setOrientationLocked(false).setPrompt(prompt),
    )

    private fun requestConnect() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) notifications.launch(Manifest.permission.POST_NOTIFICATIONS)
        else connect()
    }

    private fun connect() {
        lifecycleScope.launch(Dispatchers.IO) { model.node.setWanted(true) }
        val consent = VpnService.prepare(this)
        if (consent == null) BindnetVpnService.start(this) else vpnPermission.launch(consent)
    }

    /** Um toque: o assistente faz o caminho e só para na confirmação e no código. */
    private fun installCertificate() {
        val ca = model.node.current.value.pairing?.peerCa ?: return
        if (!model.installer.manual || !CertificateAssistant.supported(this)) return installByHand()
        CertificateAssistant.start(this, ca)?.let {
            open(it)
            Toast.makeText(this, "Ligue «${getString(R.string.assistant_name)}» e o resto é automático", Toast.LENGTH_LONG).show()
        }
    }

    private fun installByHand() {
        val screen = runCatching { model.installer.prepare(checkNotNull(model.node.current.value.pairing).peerCa) }
            .getOrElse { return model.say(it.message ?: "Não foi possível preparar o certificado.") }
        open(screen)
        // O caminho continua à vista já dentro das definições.
        if (model.installer.manual) Toast.makeText(this, CaInstaller.PATH, Toast.LENGTH_LONG).show()
    }

    private fun open(intent: Intent) {
        try {
            startActivity(intent)
        } catch (_: ActivityNotFoundException) {
            model.say("Este celular não tem um ecrã para abrir isto.")
        }
    }

    companion object {
        const val SHOW_FILES = "com.bindnet.node.SHOW_FILES"
        private const val MAX_MEDIA = 50
    }
}
