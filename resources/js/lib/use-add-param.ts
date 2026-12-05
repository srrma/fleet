import { useEffect, useRef } from 'react';
import { useSearchParams } from 'react-router-dom';

export function useAddParam(onAdd: () => void) {
    const [params, setParams] = useSearchParams();
    const callback = useRef(onAdd);
    callback.current = onAdd;

    useEffect(() => {
        if (params.get('add') !== '1') return;
        callback.current();
        const next = new URLSearchParams(params);
        next.delete('add');
        setParams(next, { replace: true });
    }, [params, setParams]);
}
