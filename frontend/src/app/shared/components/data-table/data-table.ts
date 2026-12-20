
import {
  Component,
  computed,
  input,
  output,
  signal,
} from '@angular/core';

// =====================================================
// COLUMN CONFIGURATION
// =====================================================

export interface DataTableColumn<T extends object> {
  key: Extract<keyof T, string>;
  label: string;
  sortable?: boolean;
  searchable?: boolean;
  filterable?: boolean;
  align?: 'left' | 'center' | 'right';
  format?: (value: unknown, row: T) => string;
}

// =====================================================
// ROW ACTION CONFIGURATION
// =====================================================

export interface DataTableAction<T extends object> {
  id: string;
  label: (row: T) => string;
  className?: (row: T) => string;
  disabled?: (row: T) => boolean;
}

export interface DataTableActionEvent<T extends object> {
  actionId: string;
  row: T;
}

// =====================================================
// DATA TABLE COMPONENT
// =====================================================

@Component({
  selector: 'app-data-table',
  standalone: true,
  templateUrl: './data-table.html',
  styleUrl: './data-table.scss',
})
export class DataTableComponent<T extends object> {

  // INPUTS
  readonly rows = input.required<readonly T[]>();

  readonly columns = input.required<
    readonly DataTableColumn<T>[]
  >();

  readonly actions = input<readonly DataTableAction<T>[]>([]);

  readonly emptyMessage = input<string>('No records found.');

  readonly searchPlaceholder = input<string>('Search records...');

  // SERVER-SIDE CONFIGURATION
  readonly serverSide = input<boolean>(false);

  readonly totalRecords = input<number | null>(null);

  readonly page = input<number>(1);

  readonly serverPageSize = input<number>(10);

  // OUTPUT EVENTS
  readonly searchChange = output<string>();

  readonly pageChange = output<number>();

  readonly pageSizeChange = output<number>();

  readonly rowAction = output<DataTableActionEvent<T>>();

  // LOCAL STATE
  readonly searchTerm = signal('');

  readonly filterColumn = signal('all');

  readonly filterValue = signal('');

  readonly sortKey = signal<Extract<keyof T, string> | null>(null);

  readonly sortDirection = signal<'asc' | 'desc'>('asc');

  readonly currentPage = signal(1);

  readonly pageSize = signal(10);

  // 2 is temporarily included to test server-side pagination.
  readonly pageSizeOptions = [2, 5, 10, 25, 50];

  // =====================================================
  // EFFECTIVE PAGINATION
  // =====================================================

  readonly effectivePageSize = computed(() =>
    this.serverSide()
      ? this.serverPageSize()
      : this.pageSize(),
  );

  readonly totalItems = computed(() => {
    if (this.serverSide()) {
      return Math.max(
        0,
        this.totalRecords() ?? this.rows().length,
      );
    }

    return this.sortedRows().length;
  });

  readonly totalPages = computed(() =>
    Math.max(
      1,
      Math.ceil(
        this.totalItems() / this.effectivePageSize(),
      ),
    ),
  );

  readonly effectiveCurrentPage = computed(() => {
    const requestedPage = this.serverSide()
      ? this.page()
      : this.currentPage();

    return Math.min(
      Math.max(requestedPage, 1),
      this.totalPages(),
    );
  });

  // Compatibility with the existing HTML template.
  readonly effectivePage = this.effectiveCurrentPage;

  // =====================================================
  // FILTERABLE COLUMNS
  // =====================================================

  readonly filterableColumns = computed(() =>
    this.columns().filter(
      (column) => column.filterable !== false,
    ),
  );

  // =====================================================
  // SEARCH AND FILTER
  // =====================================================

  readonly filteredRows = computed(() => {
    const columns = this.columns();
    let result = [...this.rows()];

    const search = this.searchTerm()
      .trim()
      .toLocaleLowerCase();

    // Server-side search is handled by the backend.
    if (search && !this.serverSide()) {
      const searchableColumns = columns.filter(
        (column) => column.searchable !== false,
      );

      result = result.filter((row) =>
        searchableColumns.some((column) =>
          this.displayValue(row, column)
            .toLocaleLowerCase()
            .includes(search),
        ),
      );
    }

    // Client-side field filtering.
    const filterText = this.filterValue()
      .trim()
      .toLocaleLowerCase();

    if (filterText) {
      const selectedColumn = this.filterColumn();

      const columnsToFilter =
        selectedColumn === 'all'
          ? columns.filter(
              (column) => column.filterable !== false,
            )
          : columns.filter(
              (column) =>
                column.key === selectedColumn &&
                column.filterable !== false,
            );

      result = result.filter((row) =>
        columnsToFilter.some((column) =>
          this.displayValue(row, column)
            .toLocaleLowerCase()
            .includes(filterText),
        ),
      );
    }

    return result;
  });

  // =====================================================
  // SORTING
  // =====================================================

  readonly sortedRows = computed(() => {
    const result = [...this.filteredRows()];
    const key = this.sortKey();

    if (key === null) {
      return result;
    }

    const column = this.columns().find(
      (item) => item.key === key,
    );

    if (!column || column.sortable === false) {
      return result;
    }

    const direction =
      this.sortDirection() === 'asc' ? 1 : -1;

    return result.sort((a, b) =>
      direction * this.compareValues(
        a[column.key],
        b[column.key],
      ),
    );
  });

  // =====================================================
  // PAGINATED ROWS
  // =====================================================

  readonly pagedRows = computed(() => {
    const records = this.sortedRows();

    // Backend already returns the requested page.
    if (this.serverSide()) {
      return records;
    }

    const start =
      (this.effectiveCurrentPage() - 1) *
      this.effectivePageSize();

    return records.slice(
      start,
      start + this.effectivePageSize(),
    );
  });

  readonly rangeStart = computed(() =>
    this.totalItems() === 0
      ? 0
      : (this.effectiveCurrentPage() - 1) *
          this.effectivePageSize() + 1,
  );

  readonly rangeEnd = computed(() =>
    Math.min(
      this.effectiveCurrentPage() *
        this.effectivePageSize(),
      this.totalItems(),
    ),
  );

  readonly hasActiveFilters = computed(() =>
    this.searchTerm().trim().length > 0 ||
    this.filterValue().trim().length > 0,
  );

  // =====================================================
  // CELL VALUE FORMATTING
  // =====================================================

  displayValue(
    row: T,
    column: DataTableColumn<T>,
  ): string {
    const value = row[column.key];

    if (column.format) {
      return column.format(value, row);
    }

    return this.toText(value);
  }

  private toText(value: unknown): string {
    if (
      value === null ||
      value === undefined ||
      value === ''
    ) {
      return '—';
    }

    if (typeof value === 'boolean') {
      return value ? 'Yes' : 'No';
    }

    if (value instanceof Date) {
      return value.toLocaleDateString();
    }

    return String(value);
  }

  // =====================================================
  // VALUE COMPARISON
  // =====================================================

  private compareValues(
    left: unknown,
    right: unknown,
  ): number {
    if (left === right) {
      return 0;
    }

    if (left === null || left === undefined) {
      return -1;
    }

    if (right === null || right === undefined) {
      return 1;
    }

    if (
      typeof left === 'number' &&
      typeof right === 'number'
    ) {
      return left - right;
    }

    if (
      left instanceof Date &&
      right instanceof Date
    ) {
      return left.getTime() - right.getTime();
    }

    return String(left).localeCompare(
      String(right),
      undefined,
      {
        numeric: true,
        sensitivity: 'base',
      },
    );
  }

  // =====================================================
  // SEARCH HANDLER
  // =====================================================

  onSearchInput(event: Event): void {
    const target = event.target as HTMLInputElement;

    this.searchTerm.set(target.value);

    if (this.serverSide()) {
      this.searchChange.emit(target.value);
    } else {
      this.currentPage.set(1);
    }
  }

  // =====================================================
  // FILTER HANDLERS
  // =====================================================

  onFilterColumnChange(event: Event): void {
    const target = event.target as HTMLSelectElement;

    this.filterColumn.set(target.value);
    this.currentPage.set(1);
  }

  onFilterValueChange(event: Event): void {
    const target = event.target as HTMLInputElement;

    this.filterValue.set(target.value);
    this.currentPage.set(1);
  }

  // =====================================================
  // SORT HANDLER
  // =====================================================

  toggleSort(column: DataTableColumn<T>): void {
    if (column.sortable === false) {
      return;
    }

    if (this.sortKey() === column.key) {
      this.sortDirection.update((direction) =>
        direction === 'asc' ? 'desc' : 'asc',
      );
    } else {
      this.sortKey.set(column.key);
      this.sortDirection.set('asc');
    }

    this.currentPage.set(1);
  }

  // =====================================================
  // PAGE SIZE HANDLER
  // =====================================================

  onPageSizeChange(event: Event): void {
    const target = event.target as HTMLSelectElement;
    const size = Number(target.value);

    if (!this.pageSizeOptions.includes(size)) {
      return;
    }

    if (this.serverSide()) {
      this.pageSizeChange.emit(size);
    } else {
      this.pageSize.set(size);
      this.currentPage.set(1);
    }
  }

  // =====================================================
  // PAGE NAVIGATION
  // =====================================================

  goToPage(nextPage: number): void {
    const validPage = Math.max(
      1,
      Math.min(nextPage, this.totalPages()),
    );

    if (this.serverSide()) {
      this.pageChange.emit(validPage);
    } else {
      this.currentPage.set(validPage);
    }
  }

  previousPage(): void {
    this.goToPage(this.effectiveCurrentPage() - 1);
  }

  nextPage(): void {
    this.goToPage(this.effectiveCurrentPage() + 1);
  }

  // =====================================================
  // ROW ACTIONS
  // =====================================================

  actionLabel(
    action: DataTableAction<T>,
    row: T,
  ): string {
    return action.label(row);
  }

  actionClass(
    action: DataTableAction<T>,
    row: T,
  ): string {
    return action.className?.(row) ?? '';
  }

  isActionDisabled(
    action: DataTableAction<T>,
    row: T,
  ): boolean {
    return action.disabled?.(row) ?? false;
  }

  triggerRowAction(
    action: DataTableAction<T>,
    row: T,
  ): void {
    if (this.isActionDisabled(action, row)) {
      return;
    }

    this.rowAction.emit({
      actionId: action.id,
      row,
    });
  }

  // =====================================================
  // CLEAR FILTERS
  // =====================================================

  clearFilters(): void {
    this.searchTerm.set('');
    this.filterColumn.set('all');
    this.filterValue.set('');

    if (this.serverSide()) {
      this.searchChange.emit('');
    } else {
      this.currentPage.set(1);
    }
  }
}

