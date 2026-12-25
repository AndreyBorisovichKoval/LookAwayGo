# Графика LookAwayGo

Иконка рисуется функцией Logo в [internal/ui/ui.go](../internal/ui/ui.go). Геометрия глаза, радужки и блика задана в коде. В [assets/LookAwayGo.ico](../assets/LookAwayGo.ico) сохранены восемь размеров от 16 до 256 пикселей. Для 12 векторных пар используются оригинальные контуры, кривые век и палитры в [internal/eyes/art.go](../internal/eyes/art.go).

## Детали глаз в 0.1.8-alpha

Слева показаны фрагменты 0.1.7-alpha, справа — 0.1.8-alpha. В верхнем ряду «Лагуна» при ширине пары 1920 пикселей. В нижнем ряду «Аврора» в исходном разрешении с веком, открытым наполовину. Использованы одинаковые позы и масштаб до коррекции яркости и наложения на рабочий стол.

![Сравнение двух выпусков](preview/comparison-018.png)

[Все 12 объёмных пар](preview/pairs.png) · [Портреты в трёх позах](preview/portrait-details.png) · [Анимация портретов](preview/portraits.gif)

Текстура в [optics.go](../internal/eyes/optics.go) строится один раз на время показа. Волокна разной толщины сходятся вокруг зрачка. У каждой пары свои цвета и форма. Мелкие детали ослабляются в миниатюрах, а при движении рисунок следует за зрачком. Контуры век и тени вычисляются в [lens.go](../internal/eyes/lens.go). В [human.go](../internal/eyes/human.go) ресницы портретов проецируются по линии века с плавным смешиванием соседних строк.

Команда `go run ./cmd/gallery` обновляет коллекцию, портреты и анимации. Файл comparison-018.png сохранён отдельно как контрольное сравнение версий.

## Деликатный показ 0.1.7-alpha

![Два моргания на тёмном фоне](preview/delicate.gif)

Пример отрисован на однотонном фоне с дневной яркостью и непрозрачностью 62%. Для анимации использованы 60 кадров и пауза перед повтором. [Кадр PNG](preview/delicate.png) сохраняет исходные оттенки, которые в GIF ограничены палитрой.

[Видимость днём](preview/visibility.png) · [Ночные часы](preview/visibility-night.png)

[Коррекция светлых участков](../internal/ui/eye_light.go) выполняется при выводе в окне. Она не меняет исходные иллюстрации и файлы пользователя.

## Объёмная графика 0.1.5-alpha

![Пример объёмной пары](preview/depth.gif)

В [lens.go](../internal/eyes/lens.go) задаются индивидуальные пропорции, цвета, фактура радужки, форма зрачка и материал поверхности. В [ornaments.go](../internal/eyes/ornaments.go) собраны дополнительные элементы 12 пар. [Классические иллюстрации](../internal/eyes/classic.go) используют рисунки из art.go. В минималистичном стиле остаются контуры, светлый фон и тёмные зрачки.

[Исходный размер 1920 × 960](preview/lagoon-hd.png) · [Страница графики](preview/graphics.png) · [Вся коллекция](preview/light.png)

## Сцены перерывов

![Две сцены](preview/breaks.gif)

Озеро и набережная рисуются программно в `internal/scenes` на сетке 500 × 200. В `lake.go` облака, отражения, птицы и парусник движутся с разными скоростями. В `park.go` дальние дома, деревья и ограда смещаются в нескольких планах. Положение коленей рассчитывается по положению таза и стоп, шарф и руки двигаются в ритме шага. Палитра сцены меняется с темой приложения.

В объёмном режиме [depth.go](../internal/scenes/depth.go) добавляет рассеянный свет, отражённые участки пейзажа и расходящиеся линии плитки. В озере передний план меняет положение при плавном изменении масштаба сцены. В парке ориентация тела, ног и рук рассчитывается на каждом шаге.

Для обновления картинок запусти `go run ./cmd/gallery scenes`. Полный запуск `go run ./cmd/gallery` обновляет также GIF для документации. В приложении сцены рисуются из кода, GIF для работы не требуется.

## Аврора и Атлас

В 0.1.5-alpha для двух вымышленных взрослых персонажей созданы по два изображения 1774 × 887 встроенным инструментом ImageGen. В режиме редактирования для открытых глаз использован предыдущий атлас соответствующего персонажа. Для закрытых век использована полученная новая пара. Приложение встраивает только новые PNG. Предыдущие атласы сохранены в проекте как исходный материал. Выше ширины 1774 на пару портреты интерполируются.

| Пара | Открытые | Закрытые |
|---|---|---|
| Аврора | [aurora-hd.png](../internal/eyes/textures/aurora-hd.png) | [aurora-hd-closed.png](../internal/eyes/textures/aurora-hd-closed.png) |
| Атлас | [atlas-hd.png](../internal/eyes/textures/atlas-hd.png) | [atlas-hd-closed.png](../internal/eyes/textures/atlas-hd-closed.png) |

### Запросы для обеих пар в 0.1.5-alpha

Открытые глаза

> Edit the supplied fictional adult eyes atlas for a Windows app, extract and remaster ONLY THE TOP HALF as one ultra-wide 2:1 macro photograph, 2048x1024 or wider. ONE pair of OPEN eyes looking straight ahead. Precisely preserve top half original centered eye positions, expression and identity, same color, scale, lighting, distance between eyes and crop from mid forehead to upper cheeks. Both eyes entirely within frame with pupils at 24% and 77% of canvas width and 52% of total height. Keep pores and individual fine brow hairs, extremely sharp clear detailed natural radial iris fibers and limbal rings, tiny softbox reflections. Zero beauty smoothing, zero grunge filter, no illustration or typography, no border. No second row, no closed eyes, no lower half of face.

Закрытые глаза

> Make a second exposure of this same exact fictional adult eye closeup during a relaxed blink. Change ONLY the eyelids to BOTH fully CLOSED in a relaxed unforced blink. Upper eyelids cover both eyes completely, tips of fine natural upper eyelashes curve down naturally, no part of either eyeball visible. Pixel-align the underlying skin, unchanged eyebrow hairs, expression, nose, bridge, light, color, scale, angle, original very wide 2:1 framing throughout. Photorealistic macro with extremely sharp pores and lashes. Full bleed. No typography.

### История исходных атласов

Для выпуска 0.1.3-alpha две текстуры вымышленных взрослых персонажей созданы встроенным инструментом ImageGen. Каждая текстура 1254 × 1254 содержит два состояния по 1254 × 627. Это фактический размер полученных файлов. На дисплеях с большей шириной программа интерполирует изображение. В комплекте отсутствуют фотографии реальных пользователей. Оба прежних PNG встраивались в выпуски 0.1.3-alpha и 0.1.4-alpha.

| Пара | Оригинал | Кадр из приложения |
|---|---|---|
| Аврора | [aurora.png](../internal/eyes/textures/aurora.png) | [Открытые глаза](preview/aurora.png) |
| Атлас | [atlas.png](../internal/eyes/textures/atlas.png) | [Открытые глаза](preview/atlas.png) |

[Анимированный пример](preview/portraits.gif) показывает обе пары со смещением по времени для сравнения. GIF ограничен палитрой 256 цветов. Приложение использует полноцветную графику.

[Рендерер](../internal/eyes/human.go) хранит для каждого глаза координаты уголков, радужки, линии век и ресниц. На слое кожи выделена мягкая граница. Положение радужки и зрачка меняется в пределах открытой щели. Её перекрывает подвижное веко с текстурой из второго состояния. Брови и переносица остаются неподвижными. Закрытие опережает раскрытие, у второго глаза есть небольшое смещение во времени. Уменьшение движения фиксирует открытое состояние.

## Запрос ImageGen для Авроры

> Use case: photorealistic-natural. Asset type: high-resolution animation texture atlas for a blink reminder, front-facing macro studio photography. Square image 2880x2880 or highest resolution. Exactly TWO matching horizontal panoramic crops stacked vertically, each half of equal height and full width, touching edge to edge, NO gutters, NO labels, NO text. In both panels one and the SAME adult fictional person in exactly the SAME pose, framing, light and scale photographed at two moments of a blink. Extreme closeup, the entire width from temple to temple: both eyebrows, both eyes and surrounding skin. SKIN FILLS EVERY CORNER, no background, forehead and upper cheek only, exclude tip of nose, hairline, ears and mouth. Camera directly perpendicular to the eyes, face perfectly level, no tilt, eyes at 53 percent of each panel height, pupils at 25% and 75% width. Eyebrows fully included. Top half: both eyes gently OPEN looking directly into camera with relaxed friendly gaze. Bottom half: both eyes COMPLETELY CLOSED softly with relaxed natural eyelids and downward lashes. Perfect registration, same head, exact same brows, camera fixed, ONLY eyelids move. Bright even diffuse softbox light, tiny reflected catchlights, glistening tear line, anatomically accurate eyelashes, natural skin texture and pores, ultra sharp focus on both irises. Natural, calm, gentle. No hard shadows or makeup, no glasses or accessories. No watermark. Subject: woman aged 30, striking natural grey-green irises with amber flecks and detailed radial fibers, neat chestnut brows, naturally long delicate dark lashes, warm light complexion with sparse subtle freckles.

## Запрос ImageGen для Атласа

> Use case: photorealistic-natural. Asset type: high-resolution animation texture atlas for a blink reminder, front-facing macro studio photography. Square image 2880x2880 or highest resolution. Exactly TWO matching horizontal panoramic crops stacked vertically, each half of equal height and full width, touching edge to edge, NO gutters, NO labels, NO text. In both panels one and the SAME adult fictional person in exactly the SAME pose, framing, light and scale photographed at two moments of a blink. Extreme closeup, the entire width from temple to temple: both eyebrows, both eyes and surrounding skin. SKIN FILLS EVERY CORNER, no background, forehead and upper cheek only, exclude tip of nose, hairline, ears and mouth. Camera directly perpendicular to the eyes, face perfectly level, no tilt, eyes at 53 percent of each panel height, pupils at 25% and 75% width. Eyebrows fully included. Top half: both eyes gently OPEN looking directly into camera with relaxed friendly gaze. Bottom half: both eyes COMPLETELY CLOSED softly with relaxed natural eyelids and downward lashes. Perfect registration, same head, exact same brows, camera fixed, ONLY eyelids move. Bright even diffuse softbox light, tiny reflected catchlights, glistening tear line, anatomically accurate eyelashes, natural skin texture and pores, ultra sharp focus on both irises. Natural, calm, gentle. No hard shadows or makeup, no glasses or accessories. No watermark. Subject: man aged 36, striking steel blue-grey irises with deep limbal rings and detailed radial fibers, thick natural dark brown brows and pronounced brow ridge, short natural lashes, faint smile lines and olive-toned lightly tanned skin.
