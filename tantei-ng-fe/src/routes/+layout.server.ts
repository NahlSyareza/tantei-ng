import type { LayoutServerLoad } from "./$types";

export const load: LayoutServerLoad = async ({request}) => {
    const userAgent = request.headers.get('user-agent') ?? ''
    const chUserAgentMobile = request.headers.get('sec-ch-ua-mobile')
    
    const isMobile = chUserAgentMobile == '?1' || /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(userAgent) 
    
    return {isMobile}
}