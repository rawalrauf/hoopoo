#include "switchbg.h"
#include <QColor>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QGuiApplication>
#include <QHash>
#include <QImage>
#include <QImageReader>
#include <QJsonArray>
#include <QJsonObject>
#include <QProcess>
#include <QRegularExpression>
#include <QSet>
#include <QUrl>
#include <QVector>
#include <algorithm>
#include "shared/components/switcher/switcher.h"

namespace {

const QStringList imageFilters = {
    "*.jpg", "*.jpeg", "*.png", "*.gif", "*.bmp", "*.webp", "*.avif"
};

QString readTrimmedFile(const QString &path) {
    QFile file(path);
    if (!file.open(QIODevice::ReadOnly | QIODevice::Text)) {
        return "";
    }
    return QString::fromUtf8(file.readAll()).trimmed();
}

QString formatDisplayName(const QString &raw) {
    QString spaced = raw;
    spaced.replace('_', ' ');
    spaced.replace('-', ' ');
    QStringList words = spaced.split(' ', Qt::SkipEmptyParts);
    for (QString &word : words) {
        word = word.left(1).toUpper() + word.mid(1).toLower();
    }
    return words.join(' ');
}

QString formatBackgroundName(const QString &fileName) {
    QString stem = QFileInfo(fileName).completeBaseName();
    stem.remove(QRegularExpression("^\\d+"));
    stem.remove(QRegularExpression("^-"));
    return formatDisplayName(stem);
}

QString formatSize(qint64 bytes) {
    if (bytes >= 1024 * 1024) {
        return QString::number(bytes / (1024.0 * 1024.0), 'f', 1) + " MB";
    }
    return QString::number(qMax<qint64>(1, bytes / 1024)) + " KB";
}

QJsonArray extractSwatches(const QString &path) {
    QImageReader reader(path);
    reader.setAutoTransform(true);
    const QSize originalSize = reader.size();
    if (!originalSize.isValid()) {
        return {};
    }
    reader.setScaledSize(originalSize.scaled(48, 48, Qt::KeepAspectRatio));

    QImage image = reader.read();
    if (image.isNull()) {
        return {};
    }
    image = image.convertToFormat(QImage::Format_RGB32);

    QHash<int, int> counts;
    for (int y = 0; y < image.height(); ++y) {
        const QRgb *line = reinterpret_cast<const QRgb *>(image.constScanLine(y));
        for (int x = 0; x < image.width(); ++x) {
            const int r = qRed(line[x]) >> 4;
            const int g = qGreen(line[x]) >> 4;
            const int b = qBlue(line[x]) >> 4;
            counts[(r << 8) | (g << 4) | b]++;
        }
    }

    QVector<QPair<int, int>> buckets;
    buckets.reserve(counts.size());
    for (auto it = counts.constBegin(); it != counts.constEnd(); ++it) {
        buckets.append({it.value(), it.key()});
    }
    std::sort(buckets.begin(), buckets.end(), [](const auto &a, const auto &b) {
        return a.first != b.first ? a.first > b.first : a.second > b.second;
    });

    QJsonArray swatches;
    QVector<QColor> picked;
    for (const auto &bucket : buckets) {
        const int key = bucket.second;
        const QColor color(((key >> 8) & 0xF) * 17, ((key >> 4) & 0xF) * 17, (key & 0xF) * 17);
        const bool distinct = std::none_of(picked.cbegin(), picked.cend(), [&color](const QColor &existing) {
            const int distance = qAbs(color.red() - existing.red())
                + qAbs(color.green() - existing.green())
                + qAbs(color.blue() - existing.blue());
            return distance < 100;
        });
        if (!distinct) {
            continue;
        }
        picked.append(color);
        swatches.append(color.name());
        if (picked.size() >= 5) {
            break;
        }
    }

    return swatches;
}

QJsonArray scanBackgrounds() {
    const QString home = QDir::homePath();
    const QString currentTheme = readTrimmedFile(home + "/.config/hoopoo/current/theme.name");

    QStringList dirs = { home + "/.config/hoopoo/current/theme/backgrounds" };
    if (!currentTheme.isEmpty()) {
        dirs << home + "/.config/hoopoo/backgrounds/" + currentTheme;
    }

    const QString backgroundLink = home + "/.config/hoopoo/current/background";
    const QFileInfo linkInfo(backgroundLink);
    const QString currentBackground = linkInfo.isSymLink()
        ? QFileInfo(linkInfo.symLinkTarget()).canonicalFilePath()
        : QString();

    QSet<QString> seen;
    QJsonArray items;

    for (const QString &dirPath : dirs) {
        const QDir dir(dirPath);
        const QFileInfoList files = dir.entryInfoList(imageFilters, QDir::Files | QDir::Readable, QDir::Name);
        for (const QFileInfo &file : files) {
            if (seen.contains(file.fileName())) {
                continue;
            }
            seen.insert(file.fileName());

            const QSize resolution = QImageReader(file.absoluteFilePath()).size();
            const QString badge = resolution.isValid()
                ? QString("%1 × %2").arg(resolution.width()).arg(resolution.height())
                : QString();

            const bool applied = !currentBackground.isEmpty()
                && file.canonicalFilePath() == currentBackground;
            const QString sizeText = formatSize(file.size());

            QJsonObject item;
            item["id"] = file.absoluteFilePath();
            item["title"] = formatBackgroundName(file.fileName());
            item["detail"] = "";
            item["badge"] = badge;
            item["swatches"] = QJsonArray();
            item["status"] = applied ? QString("Applied · %1").arg(sizeText) : sizeText;
            item["statusActive"] = applied;
            item["preview"] = QUrl::fromLocalFile(file.absoluteFilePath()).toString();
            items.append(item);
        }
    }

    return items;
}

}

int runSwitchBg(int argc, char *argv[]) {
    Q_UNUSED(argc);
    Q_UNUSED(argv);

    int qtArgc = 1;
    char appName[] = "hoopoo-qt-switchbg";
    char *qtArgv[] = {appName, nullptr};
    QGuiApplication app(qtArgc, qtArgv);
    app.setApplicationName("hoopoo-qt.switchbg");
    app.setDesktopFileName("hoopoo-qt.switchbg");

    Switcher::Options options;
    options.items = scanBackgrounds();
    options.searchPlaceholder = "Search wallpapers...";
    options.addLabel = "Add Background";
    options.onActivate = [](const QString &id) {
        QProcess::startDetached("hoopoo", {"theme", "bg", "set", id});
    };
    options.onAdd = [] {
        QProcess::startDetached("hoopoo", {"theme", "bg", "install"});
    };
    options.swatchesFor = [](const QString &id) {
        return extractSwatches(id);
    };

    return Switcher::run(options);
}
