package com.bindnet.node.ui.computer

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import com.bindnet.node.certificate.CaInstaller
import com.bindnet.node.model.UiState
import com.bindnet.node.ui.NodeActions
import com.bindnet.node.ui.design.Icons
import com.bindnet.node.ui.design.Panel
import com.bindnet.node.ui.design.PanelHeader
import com.bindnet.node.ui.design.PrimaryButton
import com.bindnet.node.ui.design.SecondaryButton

private val Warning = Color(0xFFE0A93B)

/** Um toque trata do caminho todo; a confirmação e o código são da pessoa. */
@Composable
fun CertificatePanel(ui: UiState, actions: NodeActions) = Panel {
    var byHand by rememberSaveable { mutableStateOf(false) }
    PanelHeader(Icons.Key, "Falta o certificado", "Sem ele o navegador avisa que a ligação não é privada.", Warning)
    if (ui.caManual && !byHand) {
        Text(
            "Na primeira vez o Android pede que autorize o Bindnet a tocar no ecrã por si. Depois só confirma o aviso e escreve o código do celular.",
            style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
    if (byHand) {
        Step(1, "Toque em Abrir definições: o ficheiro já fica guardado.")
        Step(2, CaInstaller.PATH)
        Step(3, "Volte aqui: o app confirma sozinho.")
        PrimaryButton("Abrir definições", Icons.Open, onClick = actions.installByHand)
    } else {
        PrimaryButton("Instalar certificado", Icons.Key, onClick = actions.installCertificate)
    }
    if (ui.caManual) {
        TextButton({ byHand = !byHand }, Modifier.fillMaxWidth()) { Text(if (byHand) "Instalar automaticamente" else "Fazer à mão") }
    }
}

@Composable
private fun Step(number: Int, text: String) = Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
    Box(Modifier.size(24.dp).background(MaterialTheme.colorScheme.secondaryContainer, CircleShape), Alignment.Center) {
        Text("$number", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSecondaryContainer)
    }
    Text(text, Modifier.weight(1f), style = MaterialTheme.typography.bodyMedium)
}

@Composable
fun PrivateDnsPanel(actions: NodeActions) = Panel {
    PanelHeader(Icons.Alert, "DNS privado ativo", "Com um servidor de DNS privado fixo, os nomes do computador não resolvem. Ponha-o em Automático ou Desligado.", Warning)
    SecondaryButton("Abrir definições de rede", onClick = actions.openPrivateDns)
}
