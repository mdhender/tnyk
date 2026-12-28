import * as Headless from '@headlessui/react';
import { Link as InertiaLink, type InertiaLinkProps } from '@inertiajs/react';
import React, { forwardRef } from 'react';

export const Link = forwardRef(function Link(props: InertiaLinkProps, ref: React.ForwardedRef<HTMLAnchorElement>) {
    const staticHref = typeof props.href === 'string' && props.href.endsWith('.html') ? props.href : null;

    return (
        <Headless.DataInteractive>
            {staticHref ? (
                <a href={staticHref} className={props.className} ref={ref}>
                    {props.children}
                </a>
            ) : (
                <InertiaLink {...props} ref={ref} />
            )}
        </Headless.DataInteractive>
    );
});
