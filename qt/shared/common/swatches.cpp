#include "swatches.h"
#include <QColor>
#include <QHash>
#include <QImage>
#include <QImageReader>
#include <QPair>
#include <QVector>
#include <algorithm>

namespace Swatches {

QJsonArray extract(const QString &path) {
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

}
