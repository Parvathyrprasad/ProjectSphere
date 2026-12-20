
import {
  HttpErrorResponse,
  HttpInterceptorFn,
} from '@angular/common/http';

import { catchError, throwError } from 'rxjs';

export type ApiHttpError = HttpErrorResponse & {
  apiMessage: string;
  apiCode?: string;
};

export const errorInterceptor: HttpInterceptorFn = (req, next) => {
  return next(req).pipe(
    catchError((error: HttpErrorResponse) => {
      const apiError = error.error?.error;

      let message = 'Something went wrong. Please try again.';
      let code: string | undefined;

      if (error.status === 0) {
        message = 'Cannot connect to the server. Check your connection.';
      } else if (typeof apiError?.message === 'string') {
        message = apiError.message;
      } else if (error.status >= 500) {
        message = 'Server error. Please try again later.';
      }

      if (typeof apiError?.code === 'string') {
        code = apiError.code;
      }

      const normalizedError: ApiHttpError = Object.assign(error, {
        apiMessage: message,
        apiCode: code,
      });

      return throwError(() => normalizedError);
    }),
  );
};
