export type LibraryId = "primitive" | "bootstrap" | "webawesome" | "daisyui";

export interface CatalogItem {
  id: string;
  name: string;
  library: LibraryId;
  category: string;
  description?: string;
  html: string;
  keywords?: string;
}

export interface CatalogLibrary {
  id: LibraryId;
  name: string;
  note: string;
}

export const LIBRARIES: CatalogLibrary[] = [
  {
    id: "primitive",
    name: "Примитивы",
    note: "Базовые HTML-элементы без зависимостей",
  },
  {
    id: "bootstrap",
    name: "Bootstrap 5.3",
    note: "CSS-классы Bootstrap 5.3 + data-bs-* для интерактива",
  },
  {
    id: "webawesome",
    name: "Web Awesome Core",
    note: "Веб-компоненты <wa-*>, MIT",
  },
  {
    id: "daisyui",
    name: "daisyUI 5",
    note: "Только для проектов с Tailwind CSS v4",
  },
];

export const CATALOG: CatalogItem[] = [
  // ---------------------------------------------------------------------------
  // primitive
  // ---------------------------------------------------------------------------
  {
    id: "prim-container",
    name: "Контейнер",
    library: "primitive",
    category: "Макет",
    description: "Блок div с ограничением ширины и внутренними отступами",
    html: `<div style="max-width: 960px; margin: 0 auto; padding: 16px;">
  <p style="margin: 0; color: #374151;">Содержимое контейнера</p>
</div>`,
    keywords: "div container блок обёртка",
  },
  {
    id: "prim-flex",
    name: "Flex-строка",
    library: "primitive",
    category: "Макет",
    description: "Горизонтальный ряд с выравниванием по краям",
    html: `<div style="display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 16px; border: 1px solid #e5e7eb; border-radius: 8px;">
  <span style="font-size: 15px; color: #111827;">Строка заголовка</span>
  <button type="button" style="padding: 6px 12px; border: none; border-radius: 6px; background-color: #2563eb; color: #ffffff; font-size: 14px; cursor: pointer;">Открыть</button>
</div>`,
    keywords: "flex row ряд строка",
  },
  {
    id: "prim-grid",
    name: "Сетка из 3 колонок",
    library: "primitive",
    category: "Макет",
    description: "CSS Grid с тремя равными колонками",
    html: `<div style="display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px;">
  <div style="padding: 16px; border: 1px solid #e5e7eb; border-radius: 8px; background-color: #f9fafb;">Колонка 1</div>
  <div style="padding: 16px; border: 1px solid #e5e7eb; border-radius: 8px; background-color: #f9fafb;">Колонка 2</div>
  <div style="padding: 16px; border: 1px solid #e5e7eb; border-radius: 8px; background-color: #f9fafb;">Колонка 3</div>
</div>`,
    keywords: "grid сетка колонки",
  },
  {
    id: "prim-divider",
    name: "Разделитель",
    library: "primitive",
    category: "Макет",
    description: "Горизонтальная линия hr",
    html: `<hr style="border: none; border-top: 1px solid #e5e7eb; margin: 24px 0;" />`,
    keywords: "hr line разделитель линия",
  },
  {
    id: "prim-image",
    name: "Изображение-заглушка",
    library: "primitive",
    category: "Макет",
    description: "Картинка с inline SVG в data URI, без внешних запросов",
    html: `<img src="data:image/svg+xml,%3Csvg%20xmlns='http://www.w3.org/2000/svg'%20width='640'%20height='360'%20viewBox='0%200%20640%20360'%3E%3Crect%20width='640'%20height='360'%20fill='%23e5e7eb'/%3E%3Crect%20x='40'%20y='40'%20width='560'%20height='280'%20rx='12'%20fill='%23cbd5e1'/%3E%3Ccircle%20cx='200'%20cy='150'%20r='36'%20fill='%2394a3b8'/%3E%3Cpath%20d='M80%20290L240%20190L340%20260L430%20200L560%20290Z'%20fill='%2394a3b8'/%3E%3C/svg%3E" alt="Изображение-заглушка" width="640" height="360" style="display: block; max-width: 100%; height: auto; border-radius: 12px;" />`,
    keywords: "img image картинка svg placeholder",
  },
  {
    id: "prim-button",
    name: "Кнопка",
    library: "primitive",
    category: "Кнопки",
    description: "Обычная кнопка с inline-стилями",
    html: `<button type="button" style="padding: 10px 18px; border: none; border-radius: 8px; background-color: #2563eb; color: #ffffff; font-size: 15px; font-weight: 600; cursor: pointer;">Нажмите меня</button>`,
    keywords: "button кнопка",
  },
  {
    id: "prim-link",
    name: "Ссылка",
    library: "primitive",
    category: "Навигация",
    description: "Текстовая ссылка",
    html: `<a href="#" style="color: #2563eb; text-decoration: underline; font-size: 16px;">Подробнее о сервисе</a>`,
    keywords: "a link ссылка",
  },
  {
    id: "prim-input-text",
    name: "Поле ввода (текст)",
    library: "primitive",
    category: "Формы",
    description: 'Input type="text" с подписью',
    html: `<div style="display: flex; flex-direction: column; gap: 6px; max-width: 320px;">
  <label for="prim-name" style="font-size: 14px; font-weight: 600; color: #374151;">Ваше имя</label>
  <input id="prim-name" type="text" placeholder="Введите имя" style="padding: 10px 12px; border: 1px solid #d1d5db; border-radius: 8px; font-size: 15px; color: #111827;" />
</div>`,
    keywords: "input text поле ввод",
  },
  {
    id: "prim-input-email",
    name: "Поле ввода (email)",
    library: "primitive",
    category: "Формы",
    description: 'Input type="email" с подписью',
    html: `<div style="display: flex; flex-direction: column; gap: 6px; max-width: 320px;">
  <label for="prim-email" style="font-size: 14px; font-weight: 600; color: #374151;">Электронная почта</label>
  <input id="prim-email" type="email" placeholder="name@example.ru" style="padding: 10px 12px; border: 1px solid #d1d5db; border-radius: 8px; font-size: 15px; color: #111827;" />
</div>`,
    keywords: "input email почта поле ввод",
  },
  {
    id: "prim-textarea",
    name: "Многострочное поле",
    library: "primitive",
    category: "Формы",
    description: "Textarea с подписью",
    html: `<div style="display: flex; flex-direction: column; gap: 6px; max-width: 420px;">
  <label for="prim-comment" style="font-size: 14px; font-weight: 600; color: #374151;">Комментарий</label>
  <textarea id="prim-comment" rows="4" placeholder="Напишите комментарий" style="padding: 10px 12px; border: 1px solid #d1d5db; border-radius: 8px; font-size: 15px; font-family: inherit; color: #111827; resize: vertical;"></textarea>
</div>`,
    keywords: "textarea многострочное поле",
  },
  {
    id: "prim-select",
    name: "Список выбора",
    library: "primitive",
    category: "Формы",
    description: "Select с тремя опциями",
    html: `<div style="display: flex; flex-direction: column; gap: 6px; max-width: 320px;">
  <label for="prim-city" style="font-size: 14px; font-weight: 600; color: #374151;">Город</label>
  <select id="prim-city" style="padding: 10px 12px; border: 1px solid #d1d5db; border-radius: 8px; font-size: 15px; color: #111827; background-color: #ffffff;">
    <option value="moscow">Москва</option>
    <option value="spb">Санкт-Петербург</option>
    <option value="kazan">Казань</option>
  </select>
</div>`,
    keywords: "select выпадающий список",
  },
  {
    id: "prim-checkbox",
    name: "Флажок",
    library: "primitive",
    category: "Формы",
    description: "Checkbox с подписью в label",
    html: `<label style="display: inline-flex; align-items: center; gap: 8px; font-size: 15px; color: #111827; cursor: pointer;">
  <input type="checkbox" checked style="width: 16px; height: 16px; accent-color: #2563eb;" />
  Согласен с условиями обработки данных
</label>`,
    keywords: "checkbox флажок чекбокс",
  },
  {
    id: "prim-radio-group",
    name: "Группа радиокнопок",
    library: "primitive",
    category: "Формы",
    description: "Fieldset с тремя радиокнопками",
    html: `<fieldset style="margin: 0; padding: 0; border: none;">
  <legend style="margin-bottom: 8px; font-size: 14px; font-weight: 600; color: #374151;">Способ доставки</legend>
  <div style="display: flex; flex-direction: column; gap: 8px;">
    <label style="display: inline-flex; align-items: center; gap: 8px; font-size: 15px; color: #111827; cursor: pointer;">
      <input type="radio" name="prim-delivery" value="courier" checked style="width: 16px; height: 16px; accent-color: #2563eb;" />
      Курьером
    </label>
    <label style="display: inline-flex; align-items: center; gap: 8px; font-size: 15px; color: #111827; cursor: pointer;">
      <input type="radio" name="prim-delivery" value="pickup" style="width: 16px; height: 16px; accent-color: #2563eb;" />
      Самовывоз
    </label>
    <label style="display: inline-flex; align-items: center; gap: 8px; font-size: 15px; color: #111827; cursor: pointer;">
      <input type="radio" name="prim-delivery" value="post" style="width: 16px; height: 16px; accent-color: #2563eb;" />
      Почтой
    </label>
  </div>
</fieldset>`,
    keywords: "radio радиокнопка группа",
  },
  {
    id: "prim-card",
    name: "Карточка",
    library: "primitive",
    category: "Карточки",
    description: "Карточка на чистом inline CSS",
    html: `<div style="max-width: 360px; overflow: hidden; border: 1px solid #e5e7eb; border-radius: 12px; background-color: #ffffff; box-shadow: 0 4px 12px rgba(15, 23, 42, 0.08);">
  <div style="height: 140px; background: linear-gradient(135deg, #dbeafe, #bfdbfe);"></div>
  <div style="padding: 16px 20px 20px;">
    <h3 style="margin: 0 0 8px; font-size: 18px; color: #111827;">Заголовок карточки</h3>
    <p style="margin: 0 0 16px; font-size: 14px; line-height: 1.5; color: #4b5563;">Краткое описание содержимого карточки.</p>
    <button type="button" style="padding: 8px 14px; border: none; border-radius: 8px; background-color: #2563eb; color: #ffffff; font-size: 14px; font-weight: 600; cursor: pointer;">Подробнее</button>
  </div>
</div>`,
    keywords: "card карточка блок",
  },
  {
    id: "prim-heading",
    name: "Заголовок H1",
    library: "primitive",
    category: "Текст",
    description: "Главный заголовок страницы",
    html: `<h1 style="margin: 0 0 12px; font-size: 32px; line-height: 1.2; font-weight: 700; color: #111827;">Заголовок страницы</h1>`,
    keywords: "h1 заголовок title",
  },
  {
    id: "prim-heading-h2",
    name: "Заголовок H2",
    library: "primitive",
    category: "Текст",
    description: "Заголовок раздела",
    html: `<h2 style="margin: 0 0 10px; font-size: 24px; line-height: 1.25; font-weight: 700; color: #111827;">Заголовок раздела</h2>`,
    keywords: "h2 заголовок подзаголовок",
  },
  {
    id: "prim-paragraph",
    name: "Абзац",
    library: "primitive",
    category: "Текст",
    description: "Текстовый абзац с межстрочным интервалом",
    html: `<p style="margin: 0 0 12px; font-size: 16px; line-height: 1.6; color: #374151;">Это пример абзаца. Замените текст на свой — он задаёт основной ритм страницы и хорошо читается на светлом фоне.</p>`,
    keywords: "p paragraph текст абзац",
  },
  {
    id: "prim-span",
    name: "Текст в span",
    library: "primitive",
    category: "Текст",
    description: "Выделенный строчный фрагмент текста",
    html: `<span style="display: inline-block; padding: 2px 8px; border-radius: 4px; background-color: #eef2ff; color: #3730a3; font-size: 14px;">Текстовый фрагмент</span>`,
    keywords: "span текст inline",
  },
  {
    id: "prim-list",
    name: "Маркированный список",
    library: "primitive",
    category: "Текст",
    description: "Список ul с тремя пунктами",
    html: `<ul style="margin: 0; padding-left: 20px; color: #374151; font-size: 16px; line-height: 1.8;">
  <li>Быстрая доставка по всей стране</li>
  <li>Гарантия качества на все товары</li>
  <li>Поддержка клиентов без выходных</li>
</ul>`,
    keywords: "ul list список маркированный",
  },
  {
    id: "prim-table",
    name: "Таблица",
    library: "primitive",
    category: "Таблицы",
    description: "Таблица с заголовком и тремя строками",
    html: `<div style="overflow-x: auto;">
  <table style="width: 100%; border-collapse: collapse; font-size: 15px; color: #111827;">
    <thead>
      <tr style="background-color: #f3f4f6; text-align: left;">
        <th style="padding: 10px 12px; border-bottom: 1px solid #e5e7eb;">Товар</th>
        <th style="padding: 10px 12px; border-bottom: 1px solid #e5e7eb;">Количество</th>
        <th style="padding: 10px 12px; border-bottom: 1px solid #e5e7eb;">Цена</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td style="padding: 10px 12px; border-bottom: 1px solid #e5e7eb;">Ноутбук Pro 14</td>
        <td style="padding: 10px 12px; border-bottom: 1px solid #e5e7eb;">2</td>
        <td style="padding: 10px 12px; border-bottom: 1px solid #e5e7eb;">179 980 ₽</td>
      </tr>
      <tr>
        <td style="padding: 10px 12px; border-bottom: 1px solid #e5e7eb;">Мышь беспроводная</td>
        <td style="padding: 10px 12px; border-bottom: 1px solid #e5e7eb;">3</td>
        <td style="padding: 10px 12px; border-bottom: 1px solid #e5e7eb;">5 970 ₽</td>
      </tr>
      <tr>
        <td style="padding: 10px 12px;">Монитор 27"</td>
        <td style="padding: 10px 12px;">1</td>
        <td style="padding: 10px 12px;">32 990 ₽</td>
      </tr>
    </tbody>
  </table>
</div>`,
    keywords: "table таблица",
  },
  {
    id: "prim-badge",
    name: "Бейдж",
    library: "primitive",
    category: "Обратная связь",
    description: "Небольшой ярлык статуса на inline CSS",
    html: `<span style="display: inline-flex; align-items: center; padding: 2px 10px; border-radius: 999px; background-color: #dcfce7; color: #166534; font-size: 12px; font-weight: 600;">Новинка</span>`,
    keywords: "badge бейдж ярлык метка",
  },

  // ---------------------------------------------------------------------------
  // bootstrap
  // ---------------------------------------------------------------------------
  {
    id: "bs-btn-primary",
    name: "Кнопка Primary",
    library: "bootstrap",
    category: "Кнопки",
    description: "Основная кнопка действия",
    html: `<button type="button" class="btn btn-primary">Сохранить</button>`,
    keywords: "btn primary кнопка bootstrap",
  },
  {
    id: "bs-btn-secondary",
    name: "Кнопка Secondary",
    library: "bootstrap",
    category: "Кнопки",
    description: "Второстепенная кнопка",
    html: `<button type="button" class="btn btn-secondary">Отмена</button>`,
    keywords: "btn secondary кнопка bootstrap",
  },
  {
    id: "bs-btn-outline",
    name: "Кнопка с обводкой",
    library: "bootstrap",
    category: "Кнопки",
    description: "Кнопка btn-outline-primary",
    html: `<button type="button" class="btn btn-outline-primary">Подробнее</button>`,
    keywords: "btn outline контурная кнопка bootstrap",
  },
  {
    id: "bs-btn-danger",
    name: "Кнопка Danger",
    library: "bootstrap",
    category: "Кнопки",
    description: "Кнопка опасного действия",
    html: `<button type="button" class="btn btn-danger">Удалить</button>`,
    keywords: "btn danger удалить кнопка bootstrap",
  },
  {
    id: "bs-btn-success",
    name: "Кнопка Success",
    library: "bootstrap",
    category: "Кнопки",
    description: "Кнопка подтверждения",
    html: `<button type="button" class="btn btn-success">Подтвердить</button>`,
    keywords: "btn success подтвердить кнопка bootstrap",
  },
  {
    id: "bs-btn-group",
    name: "Группа кнопок",
    library: "bootstrap",
    category: "Кнопки",
    description: "Сегментированный переключатель из трёх кнопок",
    html: `<div class="btn-group" role="group" aria-label="Период отчёта">
  <button type="button" class="btn btn-outline-secondary">День</button>
  <button type="button" class="btn btn-outline-secondary active" aria-pressed="true">Неделя</button>
  <button type="button" class="btn btn-outline-secondary">Месяц</button>
</div>`,
    keywords: "btn-group группа кнопок переключатель bootstrap",
  },
  {
    id: "bs-badge",
    name: "Бейдж",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Цветные ярлыки статусов text-bg-*",
    html: `<div class="d-flex flex-wrap gap-2">
  <span class="badge text-bg-primary">Новое</span>
  <span class="badge text-bg-success">Оплачено</span>
  <span class="badge text-bg-warning">Ожидает</span>
  <span class="badge text-bg-danger">Отменено</span>
</div>`,
    keywords: "badge бейдж ярлык статус bootstrap",
  },
  {
    id: "bs-alert-success",
    name: "Уведомление Success",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Зелёный alert об успешном действии",
    html: `<div class="alert alert-success" role="alert">
  <strong>Готово!</strong> Изменения успешно сохранены.
</div>`,
    keywords: "alert success уведомление bootstrap",
  },
  {
    id: "bs-alert-warning",
    name: "Уведомление Warning",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Жёлтый alert с предупреждением",
    html: `<div class="alert alert-warning" role="alert">
  <strong>Внимание!</strong> Проверьте введённые данные перед отправкой.
</div>`,
    keywords: "alert warning предупреждение уведомление bootstrap",
  },
  {
    id: "bs-alert-danger",
    name: "Уведомление Danger",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Красный alert об ошибке",
    html: `<div class="alert alert-danger" role="alert">
  <strong>Ошибка!</strong> Не удалось подключиться к серверу. Попробуйте ещё раз.
</div>`,
    keywords: "alert danger ошибка уведомление bootstrap",
  },
  {
    id: "bs-card",
    name: "Карточка простая",
    library: "bootstrap",
    category: "Карточки",
    description: "Card с заголовком, подзаголовком, текстом и ссылкой",
    html: `<div class="card" style="width: 18rem;">
  <div class="card-body">
    <h5 class="card-title">Заголовок карточки</h5>
    <h6 class="card-subtitle mb-2 text-body-secondary">Категория</h6>
    <p class="card-text">Краткое описание содержимого карточки. Здесь можно разместить пару предложений.</p>
    <a href="#" class="card-link">Читать далее</a>
  </div>
</div>`,
    keywords: "card карточка bootstrap",
  },
  {
    id: "bs-card-header",
    name: "Карточка с шапкой и подвалом",
    library: "bootstrap",
    category: "Карточки",
    description: "Card с card-header, card-body, card-footer и кнопкой",
    html: `<div class="card">
  <div class="card-header">Настройки профиля</div>
  <div class="card-body">
    <h5 class="card-title">Основная информация</h5>
    <p class="card-text">Укажите имя и контактные данные, чтобы получать уведомления о заказах.</p>
    <a href="#" class="btn btn-primary">Изменить</a>
  </div>
  <div class="card-footer text-body-secondary">Обновлено сегодня в 12:30</div>
</div>`,
    keywords: "card header footer карточка bootstrap",
  },
  {
    id: "bs-navbar",
    name: "Навигационная панель",
    library: "bootstrap",
    category: "Навигация",
    description: "Navbar с brand, ссылками, сворачиванием и поиском",
    html: `<nav class="navbar navbar-expand-lg bg-body-tertiary">
  <div class="container-fluid">
    <a class="navbar-brand" href="#">МойСайт</a>
    <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#demoNavbar" aria-controls="demoNavbar" aria-expanded="false" aria-label="Переключить навигацию">
      <span class="navbar-toggler-icon"></span>
    </button>
    <div class="collapse navbar-collapse" id="demoNavbar">
      <ul class="navbar-nav me-auto mb-2 mb-lg-0">
        <li class="nav-item"><a class="nav-link active" aria-current="page" href="#">Главная</a></li>
        <li class="nav-item"><a class="nav-link" href="#">Каталог</a></li>
        <li class="nav-item"><a class="nav-link" href="#">О компании</a></li>
      </ul>
      <form class="d-flex" role="search">
        <input class="form-control me-2" type="search" placeholder="Поиск" aria-label="Поиск" />
        <button class="btn btn-outline-primary" type="submit">Найти</button>
      </form>
    </div>
  </div>
</nav>`,
    keywords: "navbar меню навигация шапка bootstrap",
  },
  {
    id: "bs-breadcrumb",
    name: "Хлебные крошки",
    library: "bootstrap",
    category: "Навигация",
    description: "Breadcrumb с текущей страницей",
    html: `<nav aria-label="Хлебные крошки">
  <ol class="breadcrumb">
    <li class="breadcrumb-item"><a href="#">Главная</a></li>
    <li class="breadcrumb-item"><a href="#">Каталог</a></li>
    <li class="breadcrumb-item active" aria-current="page">Ноутбуки</li>
  </ol>
</nav>`,
    keywords: "breadcrumb крошки навигация bootstrap",
  },
  {
    id: "bs-pagination",
    name: "Пагинация",
    library: "bootstrap",
    category: "Навигация",
    description: "Pagination со страницами и активным пунктом",
    html: `<nav aria-label="Навигация по страницам">
  <ul class="pagination">
    <li class="page-item disabled"><a class="page-link" href="#" tabindex="-1" aria-disabled="true">Назад</a></li>
    <li class="page-item active" aria-current="page"><a class="page-link" href="#">1</a></li>
    <li class="page-item"><a class="page-link" href="#">2</a></li>
    <li class="page-item"><a class="page-link" href="#">3</a></li>
    <li class="page-item"><a class="page-link" href="#">Вперёд</a></li>
  </ul>
</nav>`,
    keywords: "pagination пагинация страницы bootstrap",
  },
  {
    id: "bs-dropdown",
    name: "Выпадающее меню",
    library: "bootstrap",
    category: "Навигация",
    description: 'Dropdown с data-bs-toggle="dropdown"',
    html: `<div class="dropdown">
  <button class="btn btn-primary dropdown-toggle" type="button" data-bs-toggle="dropdown" aria-expanded="false">Действия</button>
  <ul class="dropdown-menu">
    <li><a class="dropdown-item" href="#">Редактировать</a></li>
    <li><a class="dropdown-item" href="#">Дублировать</a></li>
    <li><a class="dropdown-item" href="#">Экспортировать</a></li>
    <li><hr class="dropdown-divider" /></li>
    <li><a class="dropdown-item text-danger" href="#">Удалить</a></li>
  </ul>
</div>`,
    keywords: "dropdown выпадающее меню bootstrap",
  },
  {
    id: "bs-offcanvas",
    name: "Выдвижная панель",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Offcanvas слева с кнопкой открытия",
    html: `<button class="btn btn-primary" type="button" data-bs-toggle="offcanvas" data-bs-target="#demoOffcanvas" aria-controls="demoOffcanvas">Открыть меню</button>
<div class="offcanvas offcanvas-start" tabindex="-1" id="demoOffcanvas" aria-labelledby="demoOffcanvasLabel">
  <div class="offcanvas-header">
    <h5 class="offcanvas-title" id="demoOffcanvasLabel">Меню</h5>
    <button type="button" class="btn-close" data-bs-dismiss="offcanvas" aria-label="Закрыть"></button>
  </div>
  <div class="offcanvas-body">
    <ul class="nav flex-column">
      <li class="nav-item"><a class="nav-link active" aria-current="page" href="#">Главная</a></li>
      <li class="nav-item"><a class="nav-link" href="#">Каталог</a></li>
      <li class="nav-item"><a class="nav-link" href="#">Контакты</a></li>
    </ul>
  </div>
</div>`,
    keywords: "offcanvas панель меню выдвижная bootstrap",
  },
  {
    id: "bs-nav-tabs",
    name: "Вкладки",
    library: "bootstrap",
    category: "Навигация",
    description: "Nav-tabs с тремя вкладками и содержимым",
    html: `<ul class="nav nav-tabs" id="demoTabs" role="tablist">
  <li class="nav-item" role="presentation">
    <button class="nav-link active" id="demoTabHome" data-bs-toggle="tab" data-bs-target="#demoTabHomePane" type="button" role="tab" aria-controls="demoTabHomePane" aria-selected="true">Общее</button>
  </li>
  <li class="nav-item" role="presentation">
    <button class="nav-link" id="demoTabProfile" data-bs-toggle="tab" data-bs-target="#demoTabProfilePane" type="button" role="tab" aria-controls="demoTabProfilePane" aria-selected="false">Профиль</button>
  </li>
  <li class="nav-item" role="presentation">
    <button class="nav-link" id="demoTabContact" data-bs-toggle="tab" data-bs-target="#demoTabContactPane" type="button" role="tab" aria-controls="demoTabContactPane" aria-selected="false">Контакты</button>
  </li>
</ul>
<div class="tab-content" id="demoTabsContent">
  <div class="tab-pane fade show active" id="demoTabHomePane" role="tabpanel" aria-labelledby="demoTabHome">
    <p class="mt-3">Основная информация о проекте.</p>
  </div>
  <div class="tab-pane fade" id="demoTabProfilePane" role="tabpanel" aria-labelledby="demoTabProfile">
    <p class="mt-3">Настройки профиля и предпочтения пользователя.</p>
  </div>
  <div class="tab-pane fade" id="demoTabContactPane" role="tabpanel" aria-labelledby="demoTabContact">
    <p class="mt-3">Контактные данные для связи.</p>
  </div>
</div>`,
    keywords: "tabs вкладки nav-tabs bootstrap",
  },
  {
    id: "bs-accordion",
    name: "Аккордеон",
    library: "bootstrap",
    category: "Навигация",
    description: "Accordion с тремя секциями, первая раскрыта",
    html: `<div class="accordion" id="demoAccordion">
  <div class="accordion-item">
    <h2 class="accordion-header">
      <button class="accordion-button" type="button" data-bs-toggle="collapse" data-bs-target="#demoAccordionOne" aria-expanded="true" aria-controls="demoAccordionOne">Как оформить заказ?</button>
    </h2>
    <div id="demoAccordionOne" class="accordion-collapse collapse show" data-bs-parent="#demoAccordion">
      <div class="accordion-body">Выберите товар, добавьте его в корзину и перейдите к оформлению.</div>
    </div>
  </div>
  <div class="accordion-item">
    <h2 class="accordion-header">
      <button class="accordion-button collapsed" type="button" data-bs-toggle="collapse" data-bs-target="#demoAccordionTwo" aria-expanded="false" aria-controls="demoAccordionTwo">Сколько идёт доставка?</button>
    </h2>
    <div id="demoAccordionTwo" class="accordion-collapse collapse" data-bs-parent="#demoAccordion">
      <div class="accordion-body">Обычно доставка занимает от 1 до 3 рабочих дней.</div>
    </div>
  </div>
  <div class="accordion-item">
    <h2 class="accordion-header">
      <button class="accordion-button collapsed" type="button" data-bs-toggle="collapse" data-bs-target="#demoAccordionThree" aria-expanded="false" aria-controls="demoAccordionThree">Можно ли вернуть товар?</button>
    </h2>
    <div id="demoAccordionThree" class="accordion-collapse collapse" data-bs-parent="#demoAccordion">
      <div class="accordion-body">Да, в течение 14 дней после получения заказа.</div>
    </div>
  </div>
</div>`,
    keywords: "accordion аккордеон collapse bootstrap",
  },
  {
    id: "bs-modal",
    name: "Модальное окно",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Modal с кнопкой открытия и закрытия через data-bs-*",
    html: `<button type="button" class="btn btn-primary" data-bs-toggle="modal" data-bs-target="#demoModal">Открыть окно</button>
<div class="modal fade" id="demoModal" tabindex="-1" aria-labelledby="demoModalLabel" aria-hidden="true">
  <div class="modal-dialog">
    <div class="modal-content">
      <div class="modal-header">
        <h5 class="modal-title" id="demoModalLabel">Подтверждение действия</h5>
        <button type="button" class="btn-close" data-bs-dismiss="modal" aria-label="Закрыть"></button>
      </div>
      <div class="modal-body">
        Вы уверены, что хотите сохранить изменения? Их можно будет отменить позже.
      </div>
      <div class="modal-footer">
        <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">Закрыть</button>
        <button type="button" class="btn btn-primary">Сохранить</button>
      </div>
    </div>
  </div>
</div>`,
    keywords: "modal модальное окно диалог bootstrap",
  },
  {
    id: "bs-toast",
    name: "Всплывающее уведомление",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Toast в правом нижнем углу, показан через класс show",
    html: `<div class="toast-container position-fixed bottom-0 end-0 p-3">
  <div class="toast show" role="alert" aria-live="assertive" aria-atomic="true">
    <div class="toast-header">
      <strong class="me-auto">Уведомление</strong>
      <small class="text-body-secondary">только что</small>
      <button type="button" class="btn-close" data-bs-dismiss="toast" aria-label="Закрыть"></button>
    </div>
    <div class="toast-body">Файл успешно загружен.</div>
  </div>
</div>`,
    keywords: "toast уведомление всплывающее bootstrap",
  },
  {
    id: "bs-progress",
    name: "Полоса прогресса",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Progress с полосатым анимированным заполнением",
    html: `<div class="mb-2">Загрузка файла — 65%</div>
<div class="progress" role="progressbar" aria-label="Загрузка файла" aria-valuenow="65" aria-valuemin="0" aria-valuemax="100" style="height: 12px;">
  <div class="progress-bar progress-bar-striped progress-bar-animated" style="width: 65%;"></div>
</div>`,
    keywords: "progress прогресс загрузка bootstrap",
  },
  {
    id: "bs-spinner",
    name: "Спиннер загрузки",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Spinner-border с подписью",
    html: `<div class="d-flex align-items-center gap-2">
  <div class="spinner-border text-primary" role="status">
    <span class="visually-hidden">Загрузка...</span>
  </div>
  <span>Загрузка данных...</span>
</div>`,
    keywords: "spinner спиннер загрузка loader bootstrap",
  },
  {
    id: "bs-placeholder",
    name: "Плейсхолдер загрузки",
    library: "bootstrap",
    category: "Обратная связь",
    description: "Скелетон карточки на placeholder-glow",
    html: `<div class="card" aria-hidden="true" style="max-width: 22rem;">
  <div class="card-body">
    <h5 class="card-title placeholder-glow">
      <span class="placeholder col-6"></span>
    </h5>
    <p class="card-text placeholder-glow">
      <span class="placeholder col-7"></span>
      <span class="placeholder col-4"></span>
      <span class="placeholder col-4"></span>
      <span class="placeholder col-6"></span>
      <span class="placeholder col-8"></span>
    </p>
    <a class="btn btn-primary disabled placeholder col-6" aria-disabled="true"></a>
  </div>
</div>`,
    keywords: "placeholder скелетон skeleton загрузка bootstrap",
  },
  {
    id: "bs-carousel",
    name: "Карусель",
    library: "bootstrap",
    category: "Макет",
    description: "Carousel с тремя слайдами и индикаторами",
    html: `<div id="demoCarousel" class="carousel slide" data-bs-ride="carousel">
  <div class="carousel-indicators">
    <button type="button" data-bs-target="#demoCarousel" data-bs-slide-to="0" class="active" aria-current="true" aria-label="Слайд 1"></button>
    <button type="button" data-bs-target="#demoCarousel" data-bs-slide-to="1" aria-label="Слайд 2"></button>
    <button type="button" data-bs-target="#demoCarousel" data-bs-slide-to="2" aria-label="Слайд 3"></button>
  </div>
  <div class="carousel-inner">
    <div class="carousel-item active">
      <div class="d-flex align-items-center justify-content-center bg-primary bg-gradient text-white" style="height: 320px;">
        <h2 class="m-0">Слайд 1</h2>
      </div>
    </div>
    <div class="carousel-item">
      <div class="d-flex align-items-center justify-content-center bg-success bg-gradient text-white" style="height: 320px;">
        <h2 class="m-0">Слайд 2</h2>
      </div>
    </div>
    <div class="carousel-item">
      <div class="d-flex align-items-center justify-content-center bg-secondary bg-gradient text-white" style="height: 320px;">
        <h2 class="m-0">Слайд 3</h2>
      </div>
    </div>
  </div>
  <button class="carousel-control-prev" type="button" data-bs-target="#demoCarousel" data-bs-slide="prev">
    <span class="carousel-control-prev-icon" aria-hidden="true"></span>
    <span class="visually-hidden">Предыдущий</span>
  </button>
  <button class="carousel-control-next" type="button" data-bs-target="#demoCarousel" data-bs-slide="next">
    <span class="carousel-control-next-icon" aria-hidden="true"></span>
    <span class="visually-hidden">Следующий</span>
  </button>
</div>`,
    keywords: "carousel карусель слайдер слайды bootstrap",
  },
  {
    id: "bs-ratio",
    name: "Пропорциональный блок 16:9",
    library: "bootstrap",
    category: "Макет",
    description: "Ratio-контейнер под видео или iframe",
    html: `<div class="ratio ratio-16x9" style="max-width: 640px;">
  <div class="d-flex align-items-center justify-content-center bg-dark text-white rounded">
    <span>Плеер 16:9 — вставьте сюда видео или iframe</span>
  </div>
</div>`,
    keywords: "ratio видео iframe пропорции 16x9 bootstrap",
  },
  {
    id: "bs-form-input",
    name: "Поле ввода с подписью",
    library: "bootstrap",
    category: "Формы",
    description: "Form-control с label и подсказкой form-text",
    html: `<div class="mb-3">
  <label for="demoInputName" class="form-label">Ваше имя</label>
  <input type="text" class="form-control" id="demoInputName" placeholder="Иван Петров" />
  <div class="form-text">Используется для оформления заказа.</div>
</div>`,
    keywords: "form input поле ввода label bootstrap",
  },
  {
    id: "bs-input-group",
    name: "Группа полей ввода",
    library: "bootstrap",
    category: "Формы",
    description: "Input-group с текстом-префиксом и кнопкой",
    html: `<div class="input-group">
  <span class="input-group-text" id="demoEmailAddon">@</span>
  <input type="email" class="form-control" placeholder="Электронная почта" aria-label="Электронная почта" aria-describedby="demoEmailAddon" />
  <button class="btn btn-primary" type="button">Отправить</button>
</div>`,
    keywords: "input-group группа полей префикс кнопка bootstrap",
  },
  {
    id: "bs-form-select",
    name: "Выпадающий список",
    library: "bootstrap",
    category: "Формы",
    description: "Form-select с подписью и тремя вариантами",
    html: `<div class="mb-3">
  <label for="demoSelect" class="form-label">Город</label>
  <select class="form-select" id="demoSelect">
    <option selected>Выберите город</option>
    <option value="1">Москва</option>
    <option value="2">Санкт-Петербург</option>
    <option value="3">Казань</option>
  </select>
</div>`,
    keywords: "select список form-select bootstrap",
  },
  {
    id: "bs-form-textarea",
    name: "Многострочное поле",
    library: "bootstrap",
    category: "Формы",
    description: "Form-control textarea с подписью",
    html: `<div class="mb-3">
  <label for="demoTextarea" class="form-label">Комментарий</label>
  <textarea class="form-control" id="demoTextarea" rows="4" placeholder="Напишите ваш вопрос"></textarea>
</div>`,
    keywords: "textarea многострочное поле bootstrap",
  },
  {
    id: "bs-form-check",
    name: "Флажок",
    library: "bootstrap",
    category: "Формы",
    description: "Form-check с checkbox и label",
    html: `<div class="form-check">
  <input class="form-check-input" type="checkbox" value="" id="demoCheck" checked />
  <label class="form-check-label" for="demoCheck">Согласен с условиями обработки данных</label>
</div>`,
    keywords: "checkbox флажок form-check bootstrap",
  },
  {
    id: "bs-form-switch",
    name: "Переключатель",
    library: "bootstrap",
    category: "Формы",
    description: "Form-switch с ролью switch",
    html: `<div class="form-check form-switch">
  <input class="form-check-input" type="checkbox" role="switch" id="demoSwitch" checked />
  <label class="form-check-label" for="demoSwitch">Получать уведомления на почту</label>
</div>`,
    keywords: "switch переключатель тумблер form-switch bootstrap",
  },
  {
    id: "bs-form-floating",
    name: "Плавающая подпись",
    library: "bootstrap",
    category: "Формы",
    description: "Form-floating с input и label",
    html: `<div class="form-floating mb-3">
  <input type="email" class="form-control" id="demoFloatingEmail" placeholder="name@example.ru" />
  <label for="demoFloatingEmail">Электронная почта</label>
</div>`,
    keywords: "floating label плавающая подпись поле bootstrap",
  },
  {
    id: "bs-table",
    name: "Таблица",
    library: "bootstrap",
    category: "Таблицы",
    description: "Table-striped table-hover с адаптивной обёрткой",
    html: `<div class="table-responsive">
  <table class="table table-striped table-hover align-middle">
    <thead>
      <tr>
        <th scope="col">#</th>
        <th scope="col">Товар</th>
        <th scope="col">Категория</th>
        <th scope="col">Цена</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <th scope="row">1</th>
        <td>Ноутбук Pro 14</td>
        <td>Электроника</td>
        <td>89 990 ₽</td>
      </tr>
      <tr>
        <th scope="row">2</th>
        <td>Мышь беспроводная</td>
        <td>Аксессуары</td>
        <td>1 990 ₽</td>
      </tr>
      <tr>
        <th scope="row">3</th>
        <td>Монитор 27"</td>
        <td>Электроника</td>
        <td>32 990 ₽</td>
      </tr>
    </tbody>
  </table>
</div>`,
    keywords: "table таблица table-striped bootstrap",
  },
  {
    id: "bs-list-group",
    name: "Список-меню",
    library: "bootstrap",
    category: "Навигация",
    description: "List-group с активным пунктом и бейджем",
    html: `<div class="list-group" style="max-width: 420px;">
  <a href="#" class="list-group-item list-group-item-action active" aria-current="true">Входящие</a>
  <a href="#" class="list-group-item list-group-item-action d-flex justify-content-between align-items-center">
    Отправленные
    <span class="badge text-bg-primary rounded-pill">4</span>
  </a>
  <a href="#" class="list-group-item list-group-item-action">Черновики</a>
  <a href="#" class="list-group-item list-group-item-action disabled" aria-disabled="true">Корзина</a>
</div>`,
    keywords: "list-group список меню bootstrap",
  },

  // ---------------------------------------------------------------------------
  // webawesome
  // ---------------------------------------------------------------------------
  {
    id: "wa-btn-brand",
    name: "Кнопка Brand",
    library: "webawesome",
    category: "Кнопки",
    description: 'wa-button с variant="brand"',
    html: `<wa-button variant="brand">Сохранить</wa-button>`,
    keywords: "wa-button кнопка brand webawesome",
  },
  {
    id: "wa-btn-outlined",
    name: "Кнопка с обводкой",
    library: "webawesome",
    category: "Кнопки",
    description: 'wa-button с appearance="outlined" и разными размерами',
    html: `<div style="display: flex; align-items: center; gap: 12px;">
  <wa-button variant="brand" appearance="outlined" size="small">Малая</wa-button>
  <wa-button variant="brand" appearance="outlined">Обычная</wa-button>
  <wa-button variant="brand" appearance="outlined" size="large">Большая</wa-button>
</div>`,
    keywords: "wa-button outlined обводка размер webawesome",
  },
  {
    id: "wa-input",
    name: "Поле ввода",
    library: "webawesome",
    category: "Формы",
    description: "wa-input с label, подсказкой и clearable",
    html: `<wa-input label="Ваше имя" placeholder="Иван Петров" hint="Используется для оформления заказа" clearable></wa-input>`,
    keywords: "wa-input поле ввода input webawesome",
  },
  {
    id: "wa-textarea",
    name: "Многострочное поле",
    library: "webawesome",
    category: "Формы",
    description: "wa-textarea с автоподстройкой высоты",
    html: `<wa-textarea label="Комментарий" placeholder="Напишите ваш вопрос" rows="4" resize="auto" hint="Не более 500 символов"></wa-textarea>`,
    keywords: "wa-textarea textarea многострочное webawesome",
  },
  {
    id: "wa-select",
    name: "Выпадающий список",
    library: "webawesome",
    category: "Формы",
    description: "wa-select с тремя wa-option",
    html: `<wa-select label="Город" placeholder="Выберите город" hint="Доставка доступна по всей России">
  <wa-option value="moscow">Москва</wa-option>
  <wa-option value="spb">Санкт-Петербург</wa-option>
  <wa-option value="kazan">Казань</wa-option>
</wa-select>`,
    keywords: "wa-select select список webawesome",
  },
  {
    id: "wa-checkbox",
    name: "Флажок",
    library: "webawesome",
    category: "Формы",
    description: "wa-checkbox с отмеченным состоянием",
    html: `<wa-checkbox checked>Согласен с условиями обработки данных</wa-checkbox>`,
    keywords: "wa-checkbox флажок checkbox webawesome",
  },
  {
    id: "wa-switch",
    name: "Переключатель",
    library: "webawesome",
    category: "Формы",
    description: "wa-switch с подписью",
    html: `<wa-switch>Получать уведомления на почту</wa-switch>`,
    keywords: "wa-switch переключатель тумблер webawesome",
  },
  {
    id: "wa-radio-group",
    name: "Группа радиокнопок",
    library: "webawesome",
    category: "Формы",
    description: "wa-radio-group с тремя wa-radio",
    html: `<wa-radio-group label="Способ доставки" value="courier">
  <wa-radio value="courier">Курьером</wa-radio>
  <wa-radio value="pickup">Самовывоз</wa-radio>
  <wa-radio value="post">Почтой</wa-radio>
</wa-radio-group>`,
    keywords: "wa-radio-group радио радиокнопки webawesome",
  },
  {
    id: "wa-card",
    name: "Карточка",
    library: "webawesome",
    category: "Карточки",
    description: "wa-card со слотами header и footer",
    html: `<wa-card>
  <div slot="header">
    <h3 style="margin: 0; font-size: 18px;">Заголовок карточки</h3>
    <span style="font-size: 13px; color: var(--wa-color-text-quiet);">Обновлено 5 минут назад</span>
  </div>
  <p style="margin: 0;">Краткое описание содержимого карточки. Замените текст на свой.</p>
  <div slot="footer">
    <wa-button variant="brand" size="small">Открыть</wa-button>
    <wa-button appearance="plain" size="small">Скрыть</wa-button>
  </div>
</wa-card>`,
    keywords: "wa-card карточка card webawesome",
  },
  {
    id: "wa-badge",
    name: "Бейдж",
    library: "webawesome",
    category: "Обратная связь",
    description: "wa-badge с цветными вариантами",
    html: `<div style="display: flex; flex-wrap: wrap; gap: 8px;">
  <wa-badge variant="brand">Новое</wa-badge>
  <wa-badge variant="success">Оплачено</wa-badge>
  <wa-badge variant="warning">Ожидает</wa-badge>
  <wa-badge variant="danger">Отменено</wa-badge>
</div>`,
    keywords: "wa-badge бейдж ярлык webawesome",
  },
  {
    id: "wa-alert",
    name: "Уведомление",
    library: "webawesome",
    category: "Обратная связь",
    description: "wa-alert с иконкой и атрибутом open",
    html: `<wa-alert variant="brand" open>
  <wa-icon slot="icon" name="info-circle"></wa-icon>
  <strong>Обратите внимание.</strong> Новая версия приложения уже доступна.
</wa-alert>`,
    keywords: "wa-alert уведомление alert webawesome",
  },
  {
    id: "wa-details",
    name: "Раскрывающийся блок",
    library: "webawesome",
    category: "Навигация",
    description: "wa-details с summary и открытым состоянием",
    html: `<wa-details summary="Условия доставки" open>
  <p style="margin: 0;">Доставка осуществляется ежедневно с 9:00 до 21:00. При заказе от 5 000 ₽ доставка бесплатная.</p>
</wa-details>`,
    keywords: "wa-details details раскрывающийся спойлер webawesome",
  },
  {
    id: "wa-accordion",
    name: "Аккордеон",
    library: "webawesome",
    category: "Навигация",
    description: "wa-accordion с тремя wa-accordion-item",
    html: `<wa-accordion>
  <wa-accordion-item label="Как оформить заказ?" open>
    <p style="margin: 0;">Выберите товар, добавьте его в корзину и перейдите к оформлению.</p>
  </wa-accordion-item>
  <wa-accordion-item label="Сколько идёт доставка?">
    <p style="margin: 0;">Обычно доставка занимает от 1 до 3 рабочих дней.</p>
  </wa-accordion-item>
  <wa-accordion-item label="Можно ли вернуть товар?">
    <p style="margin: 0;">Да, в течение 14 дней после получения заказа.</p>
  </wa-accordion-item>
</wa-accordion>`,
    keywords: "wa-accordion аккордеон accordion webawesome",
  },
  {
    id: "wa-tab-group",
    name: "Вкладки",
    library: "webawesome",
    category: "Навигация",
    description: "wa-tab-group с wa-tab и wa-tab-panel",
    html: `<wa-tab-group>
  <wa-tab slot="nav" panel="general">Общее</wa-tab>
  <wa-tab slot="nav" panel="profile">Профиль</wa-tab>
  <wa-tab slot="nav" panel="contacts">Контакты</wa-tab>
  <wa-tab-panel name="general">
    <p style="margin: 0;">Основная информация о проекте.</p>
  </wa-tab-panel>
  <wa-tab-panel name="profile">
    <p style="margin: 0;">Настройки профиля и предпочтения пользователя.</p>
  </wa-tab-panel>
  <wa-tab-panel name="contacts">
    <p style="margin: 0;">Контактные данные для связи.</p>
  </wa-tab-panel>
</wa-tab-group>`,
    keywords: "wa-tab-group вкладки tabs webawesome",
  },
  {
    id: "wa-dropdown",
    name: "Выпадающее меню",
    library: "webawesome",
    category: "Навигация",
    description: "wa-dropdown с триггером, пунктами и разделителем",
    html: `<wa-dropdown>
  <wa-button slot="trigger" with-caret>Действия</wa-button>
  <wa-dropdown-item value="edit">Редактировать</wa-dropdown-item>
  <wa-dropdown-item value="duplicate">Дублировать</wa-dropdown-item>
  <wa-dropdown-item value="export">Экспортировать</wa-dropdown-item>
  <wa-divider></wa-divider>
  <wa-dropdown-item value="delete" variant="danger">Удалить</wa-dropdown-item>
</wa-dropdown>`,
    keywords: "wa-dropdown выпадающее меню dropdown webawesome",
  },
  {
    id: "wa-dialog",
    name: "Диалоговое окно",
    library: "webawesome",
    category: "Обратная связь",
    description: "wa-dialog в открытом состоянии с кнопками в footer",
    html: `<wa-dialog label="Подтверждение действия" open>
  <p style="margin: 0;">Вы уверены, что хотите удалить запись? Это действие нельзя отменить.</p>
  <div slot="footer" style="display: flex; gap: 8px; justify-content: flex-end;">
    <wa-button variant="neutral" appearance="plain">Отмена</wa-button>
    <wa-button variant="danger">Удалить</wa-button>
  </div>
</wa-dialog>`,
    keywords: "wa-dialog диалог модальное окно webawesome",
  },
  {
    id: "wa-tooltip",
    name: "Подсказка",
    library: "webawesome",
    category: "Обратная связь",
    description: "wa-tooltip вокруг кнопки",
    html: `<wa-tooltip content="Скопировать ссылку на страницу">
  <wa-button appearance="outlined">Копировать</wa-button>
</wa-tooltip>`,
    keywords: "wa-tooltip подсказка тултип webawesome",
  },
  {
    id: "wa-progress-bar",
    name: "Полоса прогресса",
    library: "webawesome",
    category: "Обратная связь",
    description: "wa-progress-bar со значением 65",
    html: `<div style="display: flex; flex-direction: column; gap: 8px; max-width: 360px;">
  <span>Загрузка файла — 65%</span>
  <wa-progress-bar value="65" label="Загрузка файла"></wa-progress-bar>
</div>`,
    keywords: "wa-progress-bar прогресс загрузка webawesome",
  },
  {
    id: "wa-spinner",
    name: "Спиннер",
    library: "webawesome",
    category: "Обратная связь",
    description: "wa-spinner с текстовой подписью",
    html: `<div style="display: flex; align-items: center; gap: 12px;">
  <wa-spinner></wa-spinner>
  <span>Загрузка данных...</span>
</div>`,
    keywords: "wa-spinner спиннер загрузка webawesome",
  },
  {
    id: "wa-avatar",
    name: "Аватар",
    library: "webawesome",
    category: "Макет",
    description: "wa-avatar с инициалами рядом с именем",
    html: `<div style="display: flex; align-items: center; gap: 12px;">
  <wa-avatar initials="ИП" label="Иван Петров"></wa-avatar>
  <div>
    <div style="font-size: 15px; font-weight: 600;">Иван Петров</div>
    <div style="font-size: 13px; color: var(--wa-color-text-quiet);">ivan.petrov@example.ru</div>
  </div>
</div>`,
    keywords: "wa-avatar аватар профиль webawesome",
  },
  {
    id: "wa-divider",
    name: "Разделитель",
    library: "webawesome",
    category: "Макет",
    description: "wa-divider между двумя блоками",
    html: `<div style="max-width: 420px;">
  <p style="margin: 0 0 12px;">Раздел первый</p>
  <wa-divider></wa-divider>
  <p style="margin: 12px 0 0;">Раздел второй</p>
</div>`,
    keywords: "wa-divider разделитель линия webawesome",
  },

  // ---------------------------------------------------------------------------
  // daisyui
  // ---------------------------------------------------------------------------
  {
    id: "daisy-btn-primary",
    name: "Кнопка Primary",
    library: "daisyui",
    category: "Кнопки",
    description: "btn btn-primary",
    html: `<button type="button" class="btn btn-primary">Сохранить</button>`,
    keywords: "btn primary кнопка daisyui",
  },
  {
    id: "daisy-btn-secondary",
    name: "Кнопка Secondary",
    library: "daisyui",
    category: "Кнопки",
    description: "btn btn-secondary",
    html: `<button type="button" class="btn btn-secondary">Отмена</button>`,
    keywords: "btn secondary кнопка daisyui",
  },
  {
    id: "daisy-btn-outline",
    name: "Кнопка Outline",
    library: "daisyui",
    category: "Кнопки",
    description: "btn btn-outline btn-primary",
    html: `<button type="button" class="btn btn-outline btn-primary">Подробнее</button>`,
    keywords: "btn outline обводка кнопка daisyui",
  },
  {
    id: "daisy-btn-ghost",
    name: "Кнопка Ghost",
    library: "daisyui",
    category: "Кнопки",
    description: "Прозрачная кнопка btn-ghost",
    html: `<button type="button" class="btn btn-ghost">Пропустить</button>`,
    keywords: "btn ghost прозрачная кнопка daisyui",
  },
  {
    id: "daisy-badge",
    name: "Бейдж",
    library: "daisyui",
    category: "Обратная связь",
    description: "Badge с цветными вариантами",
    html: `<div class="flex flex-wrap gap-2">
  <span class="badge badge-primary">Новое</span>
  <span class="badge badge-success">Оплачено</span>
  <span class="badge badge-warning">Ожидает</span>
  <span class="badge badge-error">Отменено</span>
  <span class="badge badge-outline">Черновик</span>
</div>`,
    keywords: "badge бейдж ярлык daisyui",
  },
  {
    id: "daisy-alert-info",
    name: "Уведомление Info",
    library: "daisyui",
    category: "Обратная связь",
    description: "alert alert-info",
    html: `<div role="alert" class="alert alert-info">
  <span>Новая версия приложения доступна для установки.</span>
</div>`,
    keywords: "alert info уведомление daisyui",
  },
  {
    id: "daisy-alert-success",
    name: "Уведомление Success",
    library: "daisyui",
    category: "Обратная связь",
    description: "alert alert-success",
    html: `<div role="alert" class="alert alert-success">
  <span>Изменения успешно сохранены.</span>
</div>`,
    keywords: "alert success уведомление daisyui",
  },
  {
    id: "daisy-alert-warning",
    name: "Уведомление Warning",
    library: "daisyui",
    category: "Обратная связь",
    description: "alert alert-warning",
    html: `<div role="alert" class="alert alert-warning">
  <span>Проверьте введённые данные перед отправкой.</span>
</div>`,
    keywords: "alert warning предупреждение уведомление daisyui",
  },
  {
    id: "daisy-alert-error",
    name: "Уведомление Error",
    library: "daisyui",
    category: "Обратная связь",
    description: "alert alert-error",
    html: `<div role="alert" class="alert alert-error">
  <span>Не удалось подключиться к серверу. Попробуйте ещё раз.</span>
</div>`,
    keywords: "alert error ошибка уведомление daisyui",
  },
  {
    id: "daisy-loading",
    name: "Индикатор загрузки",
    library: "daisyui",
    category: "Обратная связь",
    description: "loading loading-spinner с подписью",
    html: `<div class="flex items-center gap-3">
  <span class="loading loading-spinner loading-md text-primary"></span>
  <span>Загрузка данных...</span>
</div>`,
    keywords: "loading спиннер загрузка daisyui",
  },
  {
    id: "daisy-progress",
    name: "Полоса прогресса",
    library: "daisyui",
    category: "Обратная связь",
    description: "progress progress-primary со значением 65",
    html: `<div class="flex flex-col gap-2" style="max-width: 22rem;">
  <span class="text-sm">Загрузка файла — 65%</span>
  <progress class="progress progress-primary w-full" value="65" max="100"></progress>
</div>`,
    keywords: "progress прогресс загрузка daisyui",
  },
  {
    id: "daisy-card",
    name: "Карточка",
    library: "daisyui",
    category: "Карточки",
    description: "card с card-body, card-title и card-actions",
    html: `<div class="card bg-base-100 shadow-sm" style="max-width: 24rem;">
  <div class="card-body">
    <h2 class="card-title">Заголовок карточки</h2>
    <p>Краткое описание содержимого карточки. Замените текст на свой.</p>
    <div class="card-actions justify-end">
      <button type="button" class="btn btn-primary">Подробнее</button>
    </div>
  </div>
</div>`,
    keywords: "card карточка daisyui",
  },
  {
    id: "daisy-stats",
    name: "Блок статистики",
    library: "daisyui",
    category: "Карточки",
    description: "stats с тремя показателями",
    html: `<div class="stats shadow">
  <div class="stat">
    <div class="stat-title">Пользователи</div>
    <div class="stat-value">4 820</div>
    <div class="stat-desc">+12% за месяц</div>
  </div>
  <div class="stat">
    <div class="stat-title">Заказы</div>
    <div class="stat-value">1 204</div>
    <div class="stat-desc">+8% за месяц</div>
  </div>
  <div class="stat">
    <div class="stat-title">Средний чек</div>
    <div class="stat-value">3 450 ₽</div>
    <div class="stat-desc">−2% за месяц</div>
  </div>
</div>`,
    keywords: "stats статистика показатели daisyui",
  },
  {
    id: "daisy-navbar",
    name: "Навигационная панель",
    library: "daisyui",
    category: "Навигация",
    description: "navbar с разделами и кнопками входа",
    html: `<div class="navbar bg-base-100 shadow-sm rounded-box" style="max-width: 960px;">
  <div class="navbar-start">
    <a class="btn btn-ghost text-xl">МойСайт</a>
  </div>
  <div class="navbar-center hidden lg:flex">
    <ul class="menu menu-horizontal px-1">
      <li><a>Главная</a></li>
      <li><a>Каталог</a></li>
      <li><a>О компании</a></li>
    </ul>
  </div>
  <div class="navbar-end gap-2">
    <button type="button" class="btn btn-ghost btn-sm">Войти</button>
    <button type="button" class="btn btn-primary btn-sm">Регистрация</button>
  </div>
</div>`,
    keywords: "navbar меню навигация шапка daisyui",
  },
  {
    id: "daisy-breadcrumb",
    name: "Хлебные крошки",
    library: "daisyui",
    category: "Навигация",
    description: "breadcrumbs с текущей страницей",
    html: `<div class="breadcrumbs text-sm">
  <ul>
    <li><a href="#">Главная</a></li>
    <li><a href="#">Каталог</a></li>
    <li>Ноутбуки</li>
  </ul>
</div>`,
    keywords: "breadcrumbs крошки навигация daisyui",
  },
  {
    id: "daisy-tabs",
    name: "Вкладки",
    library: "daisyui",
    category: "Навигация",
    description: "tabs tabs-box с активной вкладкой",
    html: `<div role="tablist" class="tabs tabs-box" style="max-width: 420px;">
  <a role="tab" class="tab tab-active">Общее</a>
  <a role="tab" class="tab">Профиль</a>
  <a role="tab" class="tab">Контакты</a>
</div>`,
    keywords: "tabs вкладки tabs-box daisyui",
  },
  {
    id: "daisy-collapse",
    name: "Раскрывающийся блок",
    library: "daisyui",
    category: "Навигация",
    description: "collapse collapse-arrow на checkbox",
    html: `<div class="collapse collapse-arrow bg-base-100 border border-base-300" style="max-width: 480px;">
  <input type="checkbox" checked />
  <div class="collapse-title font-semibold">Как оформить заказ?</div>
  <div class="collapse-content text-sm">
    <p>Выберите товар, добавьте его в корзину и перейдите к оформлению заказа.</p>
  </div>
</div>`,
    keywords: "collapse раскрывающийся спойлер аккордеон daisyui",
  },
  {
    id: "daisy-modal",
    name: "Модальное окно",
    library: "daisyui",
    category: "Обратная связь",
    description: "Нативный dialog.modal с modal-box и modal-action",
    html: `<dialog class="modal modal-open" open aria-label="Подтверждение действия">
  <div class="modal-box">
    <h3 class="text-lg font-bold">Подтверждение действия</h3>
    <p class="py-4">Вы уверены, что хотите удалить запись? Это действие нельзя отменить.</p>
    <div class="modal-action">
      <form method="dialog">
        <button type="submit" class="btn">Отмена</button>
      </form>
      <button type="button" class="btn btn-error">Удалить</button>
    </div>
  </div>
  <form method="dialog" class="modal-backdrop">
    <button>Закрыть</button>
  </form>
</dialog>`,
    keywords: "modal модальное окно dialog daisyui",
  },
  {
    id: "daisy-input",
    name: "Поле ввода",
    library: "daisyui",
    category: "Формы",
    description: "Fieldset с input и подписью",
    html: `<fieldset class="fieldset" style="max-width: 20rem;">
  <legend class="fieldset-legend">Ваше имя</legend>
  <input type="text" class="input" placeholder="Иван Петров" />
  <p class="label">Используется для оформления заказа</p>
</fieldset>`,
    keywords: "input поле ввода form daisyui",
  },
  {
    id: "daisy-select",
    name: "Выпадающий список",
    library: "daisyui",
    category: "Формы",
    description: "select с тремя опциями",
    html: `<select class="select" aria-label="Город" style="max-width: 20rem;">
  <option disabled selected>Выберите город</option>
  <option value="moscow">Москва</option>
  <option value="spb">Санкт-Петербург</option>
  <option value="kazan">Казань</option>
</select>`,
    keywords: "select список выпадающий daisyui",
  },
  {
    id: "daisy-textarea",
    name: "Многострочное поле",
    library: "daisyui",
    category: "Формы",
    description: "textarea с подсказкой",
    html: `<div class="flex flex-col gap-2" style="max-width: 24rem;">
  <textarea class="textarea w-full" placeholder="Напишите ваш вопрос" rows="4"></textarea>
  <p class="text-sm opacity-60">Не более 500 символов</p>
</div>`,
    keywords: "textarea многострочное поле daisyui",
  },
  {
    id: "daisy-toggle",
    name: "Переключатель",
    library: "daisyui",
    category: "Формы",
    description: "toggle toggle-primary с подписью",
    html: `<label class="flex items-center gap-3 cursor-pointer">
  <input type="checkbox" class="toggle toggle-primary" checked />
  <span>Получать уведомления на почту</span>
</label>`,
    keywords: "toggle переключатель тумблер daisyui",
  },
  {
    id: "daisy-checkbox",
    name: "Флажок",
    library: "daisyui",
    category: "Формы",
    description: "checkbox checkbox-primary с подписью",
    html: `<label class="flex items-center gap-3 cursor-pointer">
  <input type="checkbox" class="checkbox checkbox-primary" checked />
  <span>Согласен с условиями обработки данных</span>
</label>`,
    keywords: "checkbox флажок чекбокс daisyui",
  },
  {
    id: "daisy-radio",
    name: "Группа радиокнопок",
    library: "daisyui",
    category: "Формы",
    description: "radio radio-primary с тремя вариантами",
    html: `<div class="flex flex-col gap-2">
  <label class="flex items-center gap-3 cursor-pointer">
    <input type="radio" name="daisy-delivery" class="radio radio-primary" checked />
    <span>Курьером</span>
  </label>
  <label class="flex items-center gap-3 cursor-pointer">
    <input type="radio" name="daisy-delivery" class="radio radio-primary" />
    <span>Самовывоз</span>
  </label>
  <label class="flex items-center gap-3 cursor-pointer">
    <input type="radio" name="daisy-delivery" class="radio radio-primary" />
    <span>Почтой</span>
  </label>
</div>`,
    keywords: "radio радиокнопки группа daisyui",
  },
  {
    id: "daisy-table",
    name: "Таблица",
    library: "daisyui",
    category: "Таблицы",
    description: "table table-zebra с адаптивной обёрткой",
    html: `<div class="overflow-x-auto">
  <table class="table table-zebra">
    <thead>
      <tr>
        <th>#</th>
        <th>Товар</th>
        <th>Категория</th>
        <th>Цена</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <th>1</th>
        <td>Ноутбук Pro 14</td>
        <td>Электроника</td>
        <td>89 990 ₽</td>
      </tr>
      <tr>
        <th>2</th>
        <td>Мышь беспроводная</td>
        <td>Аксессуары</td>
        <td>1 990 ₽</td>
      </tr>
      <tr>
        <th>3</th>
        <td>Монитор 27"</td>
        <td>Электроника</td>
        <td>32 990 ₽</td>
      </tr>
    </tbody>
  </table>
</div>`,
    keywords: "table таблица zebra daisyui",
  },
];
