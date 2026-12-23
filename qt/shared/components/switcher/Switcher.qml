import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Effects
import QtQuick.Shapes

Window {
    id: root
    visible: false
    width: panelWidth
    height: panelHeight
    color: "transparent"
    title: "Hoopoo"

    property color bgColor: themeBackground
    property color fgColor: themeForeground
    property color accentColor: themeAccent
    property color selectionBg: themeSelectionBackground
    property color selectionFg: themeSelectionForeground
    property color color0: themeColor0
    property color color2: themeColor2
    property color color8: themeColor8

    readonly property color panelColor: Qt.lighter(bgColor, 1.10)
    readonly property color sidebarColor: Qt.rgba(fgColor.r, fgColor.g, fgColor.b, 0.05)
    readonly property color borderColor: Qt.rgba(fgColor.r, fgColor.g, fgColor.b, 0.16)
    readonly property color windowBorderColor: Qt.rgba(color8.r, color8.g, color8.b, 0.85)
    readonly property color accentMuted: Qt.rgba(accentColor.r, accentColor.g, accentColor.b, 0.82)
    readonly property color mutedColor: Qt.rgba(fgColor.r, fgColor.g, fgColor.b, 0.55)
    readonly property color hintColor: Qt.rgba(fgColor.r, fgColor.g, fgColor.b, 0.42)
    readonly property color tooltipColor: Qt.rgba(
        panelColor.r * 0.865 + fgColor.r * 0.135,
        panelColor.g * 0.865 + fgColor.g * 0.135,
        panelColor.b * 0.865 + fgColor.b * 0.135,
        1)
    readonly property int cornerRadius: 12
    readonly property int sidebarWidth: Math.max(300, Math.round(width * 0.30))

    property var allItems: []
    property var filteredItems: []
    property string searchText: ""
    property int currentIndex: -1
    property var currentItem: currentIndex >= 0 && currentIndex < filteredItems.length
                              ? filteredItems[currentIndex]
                              : null
    property var currentSwatches: []

    onCurrentIndexChanged: updateSwatches()

    Component.onCompleted: {
        allItems = JSON.parse(itemsJson)
        rebuildFiltered()
        searchField.forceActiveFocus()
    }

    Connections {
        target: controller
        function onSwatchesReady(id, swatches) {
            if (root.activeId() === id) {
                root.currentSwatches = swatches
            }
        }
    }

    function activeId() {
        if (currentIndex < 0 || currentIndex >= filteredItems.length) return ""
        return filteredItems[currentIndex].id
    }

    function updateSwatches() {
        currentSwatches = []
        var id = activeId()
        if (id !== "") {
            var count = filteredItems.length
            var nextIndex = (currentIndex + 1) % count
            var previousIndex = (currentIndex - 1 + count) % count
            controller.requestSwatches(id)
            controller.requestSwatches(filteredItems[nextIndex].id)
            controller.requestSwatches(filteredItems[previousIndex].id)
        }
    }

    function rebuildFiltered() {
        var query = searchText.trim().toLowerCase()
        var result = []
        for (var i = 0; i < allItems.length; i++) {
            var item = allItems[i]
            var haystack = item.title + " " + (item.detail || "")
            if (query === "" || haystack.toLowerCase().indexOf(query) !== -1) {
                result.push(item)
            }
        }
        filteredItems = result
        currentIndex = result.length > 0 ? 0 : -1
        updateSwatches()
    }

    function moveSelection(delta) {
        if (filteredItems.length === 0) return
        currentIndex = (currentIndex + delta + filteredItems.length) % filteredItems.length
    }

    function activateIndex(index) {
        if (index < 0 || index >= filteredItems.length) return
        controller.activate(filteredItems[index].id)
    }

    function activateCurrent() {
        activateIndex(currentIndex)
    }

    Shortcut {
        sequence: "Escape"
        onActivated: controller.cancel()
    }

    Rectangle {
        anchors.fill: parent
        radius: root.cornerRadius
        color: root.panelColor
        border.color: root.windowBorderColor
        border.width: 2

        Item {
            anchors.fill: parent
            anchors.margins: 2

            Rectangle {
                anchors.left: parent.left
                anchors.top: parent.top
                anchors.bottom: parent.bottom
                width: root.sidebarWidth
                topLeftRadius: root.cornerRadius - 2
                bottomLeftRadius: root.cornerRadius - 2
                color: root.sidebarColor
            }

            Rectangle {
                x: root.sidebarWidth
                anchors.top: parent.top
                anchors.bottom: parent.bottom
                width: 2
                color: root.borderColor
            }

            ColumnLayout {
                x: 0
                y: 0
                width: root.sidebarWidth
                height: parent.height
                spacing: 14

                Rectangle {
                    Layout.fillWidth: true
                    Layout.leftMargin: 22
                    Layout.rightMargin: 22
                    Layout.topMargin: 22
                    Layout.preferredHeight: 48
                    radius: 10
                    color: Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.05)
                    border.color: searchField.activeFocus ? root.accentMuted : root.borderColor
                    border.width: 2

                    Behavior on border.color {
                        ColorAnimation { duration: 120 }
                    }

                    RowLayout {
                        anchors.fill: parent
                        anchors.leftMargin: 14
                        anchors.rightMargin: 14
                        spacing: 12

                        Item {
                            Layout.preferredWidth: 17
                            Layout.preferredHeight: 17
                            Layout.alignment: Qt.AlignVCenter

                            Rectangle {
                                x: 1
                                y: 1
                                width: 11
                                height: 11
                                radius: 5.5
                                color: "transparent"
                                border.width: 2
                                border.color: root.mutedColor
                            }

                            Rectangle {
                                x: 10
                                y: 11
                                width: 2.5
                                height: 5.5
                                radius: 1
                                color: root.mutedColor
                                rotation: -45
                                transformOrigin: Item.TopLeft
                            }
                        }

                        TextField {
                            id: searchField
                            Layout.fillWidth: true
                            Layout.fillHeight: true
                            placeholderText: searchPlaceholder
                            placeholderTextColor: root.mutedColor
                            color: root.fgColor
                            selectionColor: root.accentColor
                            selectedTextColor: root.bgColor
                            background: null
                            font.family: themeFontFamily
                            font.pixelSize: 17
                            font.weight: Font.DemiBold
                            verticalAlignment: TextInput.AlignVCenter
                            selectByMouse: true

                            onTextChanged: {
                                root.searchText = text
                                root.rebuildFiltered()
                            }

                            Keys.onUpPressed: root.moveSelection(-1)
                            Keys.onDownPressed: root.moveSelection(1)
                            Keys.onReturnPressed: root.activateCurrent()
                            Keys.onEnterPressed: root.activateCurrent()
                            Keys.onEscapePressed: controller.cancel()
                        }
                    }
                }

                Rectangle {
                    Layout.fillWidth: true
                    Layout.leftMargin: 22
                    Layout.rightMargin: 22
                    Layout.preferredHeight: 2
                    color: root.borderColor
                }

                Item {
                    Layout.fillWidth: true
                    Layout.fillHeight: true

                    ListView {
                        id: itemList
                        anchors.fill: parent
                        anchors.leftMargin: 22
                        anchors.rightMargin: 22
                        clip: true
                        spacing: 5
                        model: root.filteredItems
                        currentIndex: root.currentIndex
                        boundsBehavior: Flickable.StopAtBounds

                        onCurrentIndexChanged: {
                            if (currentIndex >= 0) {
                                positionViewAtIndex(currentIndex, ListView.Contain)
                            }
                        }

                        delegate: Rectangle {
                            width: itemList.width
                            height: 44
                            radius: 8
                            color: index === root.currentIndex
                                ? root.accentMuted
                                : rowMouse.containsMouse
                                    ? Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.07)
                                    : "transparent"

                            Text {
                                anchors.left: parent.left
                                anchors.leftMargin: 16
                                anchors.right: rowDot.left
                                anchors.rightMargin: 12
                                anchors.verticalCenter: parent.verticalCenter
                                text: modelData.title
                                elide: Text.ElideRight
                                color: root.fgColor
                                font.family: themeFontFamily
                                font.pixelSize: 18
                                font.weight: Font.Bold
                            }

                            Rectangle {
                                id: rowDot
                                visible: index === root.currentIndex
                                width: 12
                                height: 12
                                radius: 6
                                anchors.right: parent.right
                                anchors.rightMargin: 16
                                anchors.verticalCenter: parent.verticalCenter
                                color: root.fgColor
                            }

                            MouseArea {
                                id: rowMouse
                                anchors.fill: parent
                                hoverEnabled: true
                                onClicked: root.currentIndex = index
                                onDoubleClicked: root.activateIndex(index)
                            }
                        }
                    }

                    Text {
                        anchors.centerIn: parent
                        visible: root.filteredItems.length === 0
                        text: root.allItems.length === 0 ? "Nothing here yet" : "No results"
                        color: root.mutedColor
                        font.family: themeFontFamily
                        font.pixelSize: 16
                        font.weight: Font.DemiBold
                    }
                }

                Rectangle {
                    Layout.fillWidth: true
                    Layout.leftMargin: 22
                    Layout.rightMargin: 22
                    Layout.preferredHeight: 2
                    color: root.borderColor
                }

                Rectangle {
                    Layout.fillWidth: true
                    Layout.leftMargin: 22
                    Layout.rightMargin: 22
                    Layout.preferredHeight: 46
                    visible: addLabel !== ""
                    radius: 8
                    color: addMouse.pressed
                        ? Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.10)
                        : addMouse.containsMouse
                            ? Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.07)
                            : "transparent"
                    border.color: root.borderColor
                    border.width: 2

                    Item {
                        id: primaryArea
                        anchors.left: parent.left
                        anchors.top: parent.top
                        anchors.bottom: parent.bottom
                        anchors.right: hasSecondaryAction ? divider.left : parent.right

                        Row {
                            anchors.centerIn: parent
                            spacing: 10

                            Text {
                                text: addLabel
                                color: root.fgColor
                                font.family: themeFontFamily
                                font.pixelSize: 17
                                font.weight: Font.Bold
                                anchors.verticalCenter: parent.verticalCenter
                            }
                        }

                        MouseArea {
                            id: addMouse
                            anchors.fill: parent
                            hoverEnabled: true
                            onClicked: controller.add()
                        }
                    }

                    Rectangle {
                        id: divider
                        visible: hasSecondaryAction
                        anchors.right: secondaryArea.left
                        anchors.top: parent.top
                        anchors.bottom: parent.bottom
                        anchors.topMargin: 2
                        anchors.bottomMargin: 2
                        width: 2
                        color: root.borderColor
                    }

                    Item {
                        id: secondaryArea
                        visible: hasSecondaryAction
                        anchors.right: parent.right
                        anchors.top: parent.top
                        anchors.bottom: parent.bottom
                        width: 60

                        Shape {
                            anchors.fill: parent
                            visible: secondaryMouse.containsMouse || secondaryMouse.pressed
                            antialiasing: true

                            ShapePath {
                                fillColor: secondaryMouse.pressed
                                    ? Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.10)
                                    : Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.07)
                                strokeWidth: 0
                                startX: 0
                                startY: 0

                                PathLine { x: secondaryArea.width - 8; y: 0 }
                                PathQuad {
                                    x: secondaryArea.width
                                    y: 8
                                    controlX: secondaryArea.width
                                    controlY: 0
                                }
                                PathLine {
                                    x: secondaryArea.width
                                    y: secondaryArea.height - 8
                                }
                                PathQuad {
                                    x: secondaryArea.width - 8
                                    y: secondaryArea.height
                                    controlX: secondaryArea.width
                                    controlY: secondaryArea.height
                                }
                                PathLine { x: 0; y: secondaryArea.height }
                                PathLine { x: 0; y: 0 }
                            }
                        }

                        Text {
                            anchors.centerIn: parent
                            text: "󰒓"
                            color: root.fgColor
                            font.family: themeFontFamily
                            font.pixelSize: 20
                        }

                        MouseArea {
                            id: secondaryMouse
                            anchors.fill: parent
                            hoverEnabled: true
                            onClicked: controller.secondary()
                        }

                        ToolTip {
                            id: secondaryTip
                            visible: secondaryMouse.containsMouse
                            delay: 500
                            text: secondaryTooltip
                            padding: 8

                            background: Rectangle {
                                color: root.tooltipColor
                                border.color: root.borderColor
                                border.width: 1
                                radius: 8
                            }

                            contentItem: Text {
                                text: secondaryTip.text
                                color: Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.88)
                                font.family: themeFontFamily
                                font.pixelSize: 14
                                font.weight: Font.DemiBold
                            }
                        }
                    }
                }

                Text {
                    Layout.fillWidth: true
                    Layout.leftMargin: 22
                    Layout.rightMargin: 22
                    Layout.bottomMargin: 20
                    horizontalAlignment: Text.AlignHCenter
                    text: " Navigate    Enter Select"
                    color: root.hintColor
                    font.family: themeFontFamily
                    font.pixelSize: 14
                    font.weight: Font.DemiBold
                    elide: Text.ElideRight
                }
            }

            ColumnLayout {
                anchors.left: parent.left
                anchors.leftMargin: root.sidebarWidth + 32
                anchors.right: parent.right
                anchors.rightMargin: 32
                anchors.top: parent.top
                anchors.topMargin: 32
                anchors.bottom: parent.bottom
                anchors.bottomMargin: 32
                spacing: 20

                Item {
                    id: previewFrame
                    Layout.fillWidth: true
                    Layout.fillHeight: true

                    Image {
                        id: previewImage
                        anchors.fill: parent
                        source: root.currentItem ? root.currentItem.preview : ""
                        fillMode: Image.PreserveAspectCrop
                        asynchronous: true
                        smooth: true
                        visible: false
                    }

                    MultiEffect {
                        anchors.fill: previewImage
                        source: previewImage
                        maskEnabled: true
                        maskSource: previewMask
                        maskThresholdMin: 0.5
                    }

                    Rectangle {
                        anchors.fill: parent
                        radius: 10
                        color: "transparent"
                        border.color: root.windowBorderColor
                        border.width: 2
                    }

                    Item {
                        id: previewMask
                        anchors.fill: parent
                        visible: false
                        layer.enabled: true

                        Rectangle {
                            anchors.fill: parent
                            radius: 13
                            color: "white"
                        }
                    }

                    Text {
                        anchors.centerIn: parent
                        visible: previewImage.status === Image.Error
                            || previewImage.status === Image.Null
                            || !root.currentItem
                        text: root.currentItem ? "No preview" : ""
                        color: root.mutedColor
                        font.family: themeFontFamily
                        font.pixelSize: 16
                        font.weight: Font.DemiBold
                    }
                }

                Rectangle {
                    Layout.fillWidth: true
                    Layout.preferredHeight: 48
                    radius: 8
                    color: Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.05)
                    border.color: root.borderColor
                    border.width: 2

                    RowLayout {
                        anchors.fill: parent
                        anchors.leftMargin: 18
                        anchors.rightMargin: 18
                        spacing: 14

                        Text {
                            Layout.fillWidth: true
                            text: {
                                if (!root.currentItem) return ""
                                var item = root.currentItem
                                return item.detail ? item.title + " — " + item.detail : item.title
                            }
                            elide: Text.ElideRight
                            color: root.fgColor
                            font.family: themeFontFamily
                            font.pixelSize: 17
                            font.weight: Font.Bold
                        }

                        Rectangle {
                            visible: root.currentItem && root.currentItem.badge !== ""
                            Layout.preferredHeight: 28
                            Layout.preferredWidth: badgeText.implicitWidth + 20
                            radius: 8
                            color: Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.09)

                            Text {
                                id: badgeText
                                anchors.centerIn: parent
                                text: root.currentItem ? root.currentItem.badge : ""
                                color: Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.88)
                                font.family: themeFontFamily
                                font.pixelSize: 14
                                font.weight: Font.DemiBold
                            }
                        }

                        Row {
                            spacing: 7
                            visible: root.currentSwatches.length > 0

                            Repeater {
                                model: root.currentSwatches
                                delegate: Rectangle {
                                    width: 16
                                    height: 16
                                    radius: 8
                                    color: modelData
                                    border.color: Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.18)
                                    border.width: 1
                                }
                            }
                        }

                        RowLayout {
                            spacing: 7
                            visible: root.currentItem && root.currentItem.status !== ""

                            Rectangle {
                                visible: root.currentItem ? root.currentItem.statusActive : false
                                Layout.preferredWidth: 8
                                Layout.preferredHeight: 8
                                radius: 4
                                color: root.color2
                            }

                            Text {
                                text: root.currentItem ? root.currentItem.status : ""
                                color: Qt.rgba(root.fgColor.r, root.fgColor.g, root.fgColor.b, 0.72)
                                font.family: themeFontFamily
                                font.pixelSize: 14
                                font.weight: Font.DemiBold
                            }
                        }
                    }
                }
            }
        }
    }
}
