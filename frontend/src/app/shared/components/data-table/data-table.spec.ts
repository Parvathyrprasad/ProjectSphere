

import {
  ComponentFixture,
  TestBed,
} from '@angular/core/testing';

import {
  DataTableAction,
  DataTableColumn,
  DataTableComponent,
} from './data-table';

interface TestRow {
  id: string;
  name: string;
  status: string;
}

describe('DataTableComponent', () => {
  const rows: TestRow[] = [
    { id: '1', name: 'Alice', status: 'ACTIVE' },
    { id: '2', name: 'Bob', status: 'PENDING' },
    { id: '3', name: 'Charlie', status: 'ACTIVE' },
  ];

  const columns: DataTableColumn<TestRow>[] = [
    { key: 'name', label: 'Name', sortable: true },
    { key: 'status', label: 'Status', sortable: true },
  ];

  async function createTable(
    tableRows: readonly TestRow[] = rows,
    tableActions: readonly DataTableAction<TestRow>[] = [],
  ): Promise<ComponentFixture<DataTableComponent<TestRow>>> {
    const fixture = TestBed.createComponent(
      DataTableComponent,
    ) as unknown as ComponentFixture<DataTableComponent<TestRow>>;

    fixture.componentRef.setInput('rows', tableRows);
    fixture.componentRef.setInput('columns', columns);
    fixture.componentRef.setInput('actions', tableActions);

    await fixture.whenStable();
    fixture.detectChanges();

    return fixture;
  }

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [DataTableComponent],
    }).compileComponents();
  });

  it('should create the data table', async () => {
    const fixture = await createTable();

    expect(fixture.componentInstance).toBeTruthy();
  });

  it('should render column headings and table rows', async () => {
    const fixture = await createTable();
    const element = fixture.nativeElement as HTMLElement;

    const headings = Array.from(
      element.querySelectorAll('thead th'),
    ).map((heading) => heading.textContent?.trim() ?? '');

    const tableRows = element.querySelectorAll('tbody tr');

    // Sortable headings also contain a sorting indicator.
    expect(
      headings.some((heading) => heading.startsWith('Name')),
    ).toBe(true);

    expect(
      headings.some((heading) => heading.startsWith('Status')),
    ).toBe(true);

    expect(tableRows.length).toBe(3);
    expect(element.textContent).toContain('Alice');
    expect(element.textContent).toContain('Bob');
    expect(element.textContent).toContain('Charlie');
  });

  it('should display the empty-state message when there are no rows', async () => {
    const fixture = await createTable([]);
    const element = fixture.nativeElement as HTMLElement;

    expect(element.textContent).toContain('No records found.');
    expect(element.querySelectorAll('tbody tr').length).toBe(1);
  });

  it('should filter rows using the search input', async () => {
    const fixture = await createTable();
    const element = fixture.nativeElement as HTMLElement;

    const searchInput = element.querySelector(
      '#table-search',
    ) as HTMLInputElement;

    searchInput.value = 'Alice';
    searchInput.dispatchEvent(new Event('input'));

    fixture.detectChanges();

    const tableText =
      element.querySelector('tbody')?.textContent ?? '';

    expect(tableText).toContain('Alice');
    expect(tableText).not.toContain('Bob');
    expect(tableText).not.toContain('Charlie');

    expect(fixture.componentInstance.pagedRows().length).toBe(1);
  });

  it('should sort rows in ascending and descending order', async () => {
    const fixture = await createTable();
    const element = fixture.nativeElement as HTMLElement;

    const nameSortButton = element.querySelector(
      'button[aria-label="Sort by Name"]',
    ) as HTMLButtonElement;

    // First click: ascending order.
    nameSortButton.click();
    fixture.detectChanges();

    expect(
      fixture.componentInstance.pagedRows().map((row) => row.name),
    ).toEqual(['Alice', 'Bob', 'Charlie']);

    // Second click: descending order.
    nameSortButton.click();
    fixture.detectChanges();

    expect(
      fixture.componentInstance.pagedRows().map((row) => row.name),
    ).toEqual(['Charlie', 'Bob', 'Alice']);
  });

  it('should emit the selected row action', async () => {
    const actions: DataTableAction<TestRow>[] = [
      {
        id: 'view',
        label: (row) => `View ${row.name}`,
      },
    ];

    const fixture = await createTable(rows, actions);
    const element = fixture.nativeElement as HTMLElement;

    let emittedAction:
      | {
          actionId: string;
          row: TestRow;
        }
      | undefined;

    fixture.componentInstance.rowAction.subscribe((event) => {
      emittedAction = event;
    });

    const actionButton = Array.from(
      element.querySelectorAll('button.row-action'),
    ).find(
      (button) => button.textContent?.trim() === 'View Alice',
    );

    expect(actionButton).toBeTruthy();

    (actionButton as HTMLButtonElement).click();

    expect(emittedAction).toEqual({
      actionId: 'view',
      row: rows[0],
    });
  });

  it('should disable a row action when its condition is true', async () => {
    const actions: DataTableAction<TestRow>[] = [
      {
        id: 'view',
        label: () => 'View',
        disabled: (row) => row.status === 'PENDING',
      },
    ];

    const fixture = await createTable(rows, actions);
    const element = fixture.nativeElement as HTMLElement;

    const actionButtons = Array.from(
      element.querySelectorAll('button.row-action'),
    ) as HTMLButtonElement[];

    expect(actionButtons.length).toBe(3);
    expect(actionButtons[0].disabled).toBe(false);
    expect(actionButtons[1].disabled).toBe(true);
    expect(actionButtons[2].disabled).toBe(false);
  });
});
