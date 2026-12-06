import QtQuick 2.15
import QtQuick.Controls 2.15
import QtQuick.Layouts 1.15
import QtQuick.Window 2.15

ApplicationWindow {
    id: window
    visible: true
    width: dialogWidth
    height: contentColumn.implicitHeight + 56
    minimumHeight: 240
    maximumHeight: 400
    title: dialogTitle

    flags: Qt.Dialog
    color: themeBackground

    // Handle window close event (e.g., Mod+Q) - treat as cancel
    onClosing: function(close) {
        close.accepted = false  // Prevent default close
        Qt.exit(1)  // Exit with cancel code
    }

    // Apply font globally
    font.family: themeFontFamily
    font.pixelSize: 13

    // Center on screen
    Component.onCompleted: {
        x = (Screen.desktopAvailableWidth - width) / 2
        y = (Screen.desktopAvailableHeight - height) / 2
        okButton.forceActiveFocus()
    }

    // Close on Escape key
    Shortcut {
        sequence: "Escape"
        onActivated: Qt.exit(1)
    }

    ColumnLayout {
        id: contentColumn
        anchors.fill: parent
        anchors.margins: 10
        spacing: 0

        // Icon at top with colored gradient background
        Item {
            Layout.alignment: Qt.AlignHCenter
            Layout.preferredWidth: 48
            Layout.preferredHeight: 48
            Layout.maximumHeight: 48
            visible: dialogIcon !== ""

            // Outer ring (fade effect)
            Rectangle {
                anchors.centerIn: parent
                width: 48
                height: 48
                radius: 24
                color: themeAccent
                opacity: 0.15
            }

            // Middle ring
            Rectangle {
                anchors.centerIn: parent
                width: 38
                height: 38
                radius: 19
                color: themeAccent
                opacity: 0.25
            }

            // Inner circle (solid)
            Rectangle {
                anchors.centerIn: parent
                width: 28
                height: 28
                radius: 14
                color: themeAccent

                // Icon character/emoji
                Label {
                    anchors.centerIn: parent
                    text: dialogIcon
                    font.pixelSize: 18
                    font.bold: true
                    color: themeBackground
                }
            }
        }

        // Title/Heading
        Label {
            Layout.fillWidth: true
            Layout.leftMargin: 40
            Layout.rightMargin: 40
            text: dialogTitle
            font.pixelSize: 18
            font.bold: true
            horizontalAlignment: Text.AlignHCenter
            wrapMode: Text.WordWrap
            maximumLineCount: 2
            color: themeForeground
        }

        // Message text (scrollable if too long)
        Item {
            Layout.fillWidth: true
            Layout.leftMargin: 60
            Layout.rightMargin: 60
            Layout.preferredHeight: hasMessage ? Math.min(messageLabel.implicitHeight, 125) : 0
            Layout.maximumHeight: hasMessage ? 125 : 0
            visible: hasMessage

            ScrollView {
                anchors.fill: parent
                clip: true

                ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
                ScrollBar.vertical.policy: ScrollBar.AsNeeded

                Label {
                    id: messageLabel
                    width: parent.parent.width
                    text: dialogMessage
                    font.pixelSize: 13
                    horizontalAlignment: Text.AlignHCenter
                    verticalAlignment: Text.AlignVCenter
                    color: themeForeground
                    opacity: 0.8
                    wrapMode: Text.WordWrap
                }
            }
        }

        // Progress bar (optional, shows when progressTime or hasProgressPercent is set)
        Item {
            Layout.fillWidth: true
            Layout.leftMargin: 40
            Layout.rightMargin: 40
            Layout.preferredHeight: (progressTime > 0 || hasProgressPercent) ? 24 : 0
            Layout.maximumHeight: (progressTime > 0 || hasProgressPercent) ? 24 : 0
            visible: progressTime > 0 || hasProgressPercent

            RowLayout {
                anchors.fill: parent
                spacing: 10
                // Progress bar container
                Rectangle {
                    Layout.fillWidth: true
                    Layout.preferredHeight: 6
                    color: themeColor8
                    opacity: 0.2
                    radius: 3

                    Rectangle {
                        id: progressBar
                        anchors.left: parent.left
                        anchors.top: parent.top
                        anchors.bottom: parent.bottom
                        width: progressTime > 0 ?
                               parent.width * (1 - (remainingTime / progressTime)) :
                               parent.width * (currentPercent / 100)
                        color: themeAccent
                        radius: 3

                        Behavior on width {
                            NumberAnimation { duration: 100 }
                        }
                    }
                }

                // Progress text (time or percentage)
                Label {
                    Layout.preferredWidth: 20
                    text: hasProgressPercent ?
                          Math.floor(currentPercent) + "%" :
                          Math.ceil(remainingTime) + "s"
                    font.pixelSize: 13
                    font.weight: Font.Medium
                    horizontalAlignment: Text.AlignRight
                    color: themeForeground
                    opacity: 0.7
                }
            }
        }

        // Buttons
        RowLayout {
            Layout.alignment: Qt.AlignHCenter
            Layout.fillWidth: false
            spacing: 15

            Button {
                id: cancelButton
                text: cancelButtonLabel
                implicitWidth: 160
                implicitHeight: 40

                background: Rectangle {
                    color: parent.pressed ? Qt.darker(themeBackground, 1.3) :
                           parent.hovered ? Qt.lighter(themeBackground, 1.25) :
                           themeBackground
                    border.color: themeColor8
                    border.width: 1
                    radius: 8
                }

                contentItem: Text {
                    text: parent.text
                    font.family: parent.font.family
                    font.pixelSize: 13
                    font.weight: Font.Bold
                    color: themeForeground
                    horizontalAlignment: Text.AlignHCenter
                    verticalAlignment: Text.AlignVCenter
                }

                onClicked: {
                    Qt.exit(1)
                }

                Keys.onReturnPressed: clicked()
                Keys.onEnterPressed: clicked()
            }

            Button {
                id: okButton
                text: okButtonLabel
                implicitWidth: 160
                implicitHeight: 40
                focus: true

                background: Rectangle {
                    color: parent.pressed ? Qt.darker(themeAccent, 1.2) :
                           parent.hovered ? Qt.lighter(themeAccent, 1.1) :
                           themeAccent
                    radius: 8
                }

                contentItem: Text {
                    text: parent.text
                    font.family: parent.font.family
                    font.pixelSize: 13
                    font.weight: Font.Bold
                    color: themeBackground
                    horizontalAlignment: Text.AlignHCenter
                    verticalAlignment: Text.AlignVCenter
                }

                onClicked: {
                    Qt.exit(0)
                }

                Keys.onReturnPressed: clicked()
                Keys.onEnterPressed: clicked()
            }
        }
    }

    // Track remaining time for progress bar
    property real remainingTime: progressTime
    property real currentPercent: 0  // TODO: Needs external control mechanism (stdin/D-Bus/file)

    // Progress timer (updates progress bar when progressTime is set)
    Timer {
        interval: 100
        running: progressTime > 0
        repeat: true
        onTriggered: {
            remainingTime -= 0.1
            if (remainingTime <= 0) {
                remainingTime = 0
            }
        }
    }

    // Auto-close timer (independent of progress bar)
    Timer {
        interval: closeAfter * 1000
        running: closeAfter > 0
        repeat: false
        onTriggered: {
            Qt.exit(1)
        }
    }
}
